package guard_test

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net/internal/guard"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const ownRefusal = "an extension can't call Crowbar's own address"

type listening []netip.AddrPort

func (l listening) Listening() (
	[]netip.AddrPort,
	error,
) {
	return l, nil
}

type unknownListening struct{}

func (unknownListening) Listening() (
	[]netip.AddrPort,
	error,
) {
	return nil, errors.New("no interfaces")
}

func serveAt(
	t *testing.T,
	address string,
	handler http.Handler,
) (
	server *httptest.Server,
	at netip.AddrPort,
) {
	t.Helper()
	bound, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", address)
	require.NoError(t, err)
	server = &httptest.Server{Listener: bound, Config: &http.Server{Handler: handler}}
	server.Start()
	t.Cleanup(server.Close)
	return server, netip.MustParseAddrPort(bound.Addr().String())
}

func answering(
	w http.ResponseWriter,
	_ *http.Request,
) {
	_, _ = w.Write([]byte("answered"))
}

func engineServer(
	t *testing.T,
	address string,
) (
	at netip.AddrPort,
) {
	t.Helper()
	_, at = serveAt(t, address, http.HandlerFunc(func(
		_ http.ResponseWriter,
		r *http.Request,
	) {
		t.Errorf("the Engine was reached: %s", r.URL)
	}))
	return at
}

func get(
	t *testing.T,
	transport http.RoundTripper,
	raw string,
) (
	body string,
	err error,
) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, raw, http.NoBody)
	require.NoError(t, err)
	reply, err := (&http.Client{Transport: transport}).Do(request)
	if err != nil {
		return "", err
	}
	read, err := io.ReadAll(reply.Body)
	return string(read), errors.Join(err, reply.Body.Close())
}

func guardedGet(
	t *testing.T,
	engine guard.Engine,
	raw string,
) (
	body string,
	err error,
) {
	t.Helper()
	return get(t, guard.Guard(&http.Transport{}, engine), raw)
}

func assertOwnRefusal(
	t *testing.T,
	err error,
) {
	t.Helper()
	var invalid fault.Invalid
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, ownRefusal, invalid.Reason)
}

type ownAddressCase struct {
	name string
	bind string
	host string
}

func (tt ownAddressCase) run(
	t *testing.T,
) {
	at := engineServer(t, tt.bind)
	raw := "http://" + net.JoinHostPort(tt.host, strconv.Itoa(int(at.Port()))) + "/v1/grants"
	redirecting := httptest.NewServer(http.RedirectHandler(raw, http.StatusFound))
	t.Cleanup(redirecting.Close)

	for _, target := range []string{raw, redirecting.URL} {
		_, err := guardedGet(t, listening{at}, target)

		assertOwnRefusal(t, err)
	}
}

func hasIPv6(
	t *testing.T,
) bool {
	t.Helper()
	bound, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "[::1]:0")
	if err != nil {
		return false
	}
	require.NoError(t, bound.Close())
	return true
}

func TestGuardNeverReachesTheEngine(t *testing.T) {
	tests := []ownAddressCase{
		{name: "IPv4", bind: "127.0.0.1:0", host: "127.0.0.1"},
		{name: "name", bind: "127.0.0.1:0", host: "localhost"},
		{name: "IPv4-mapped address", bind: "127.0.0.1:0", host: "::ffff:127.0.0.1"},
		{name: "unspecified address", bind: "127.0.0.1:0", host: "0.0.0.0"},
		{name: "every interface", bind: "0.0.0.0:0", host: "127.0.0.1"},
	}
	if hasIPv6(t) {
		tests = append(tests,
			ownAddressCase{name: "IPv6", bind: "[::1]:0", host: "::1"},
			ownAddressCase{name: "unspecified IPv6", bind: "[::1]:0", host: "::"},
		)
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestGuardKnowsEverySpellingOfTheEngineAddress(t *testing.T) {
	service, at := serveAt(t, "127.0.0.1:0", http.HandlerFunc(answering))
	for _, spelled := range []string{"::1", "::", "0.0.0.0", "::ffff:127.0.0.1", "127.0.0.2", "::1%lo"} {
		t.Run(spelled, func(t *testing.T) {
			engine := listening{netip.AddrPortFrom(netip.MustParseAddr(spelled), at.Port())}

			_, err := guardedGet(t, engine, service.URL)

			assertOwnRefusal(t, err)
		})
	}
}

func TestGuardReachesOtherServices(t *testing.T) {
	service, at := serveAt(t, "127.0.0.1:0", http.HandlerFunc(answering))
	other := engineServer(t, "127.0.0.1:0")
	elsewhere := netip.AddrPortFrom(netip.MustParseAddr("192.0.2.1"), at.Port())
	tests := []struct {
		name   string
		engine guard.Engine
	}{
		{name: "the Engine only has a socket", engine: listening{}},
		{name: "the Engine is on another port", engine: listening{other}},
		{name: "another machine's address on the same port", engine: listening{elsewhere}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := guardedGet(t, tt.engine, service.URL)

			require.NoError(t, err)
			require.Equal(t, "answered", body)
		})
	}
}

func TestGuardRefusesWhenTheEngineAddressesAreUnknown(t *testing.T) {
	service := httptest.NewServer(http.HandlerFunc(answering))
	defer service.Close()

	_, err := guardedGet(t, unknownListening{}, service.URL)

	require.ErrorContains(t, err, "no interfaces")
}

func throughProxy(
	t *testing.T,
) (
	transport *http.Transport,
) {
	t.Helper()
	proxy := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(proxy.Close)
	through, err := url.Parse(proxy.URL)
	require.NoError(t, err)
	return guard.Guard(&http.Transport{Proxy: http.ProxyURL(through)}, listening{})
}

func TestGuardSendsPlainHTTPPastTheProxy(t *testing.T) {
	service := httptest.NewServer(http.HandlerFunc(answering))
	defer service.Close()

	body, err := get(t, throughProxy(t), service.URL)

	require.NoError(t, err)
	require.Equal(t, "answered", body)
}

func TestGuardSendsHTTPSThroughTheProxy(t *testing.T) {
	_, err := get(t, throughProxy(t), "https://a.test/")

	require.ErrorContains(t, err, "Not Found")
}
