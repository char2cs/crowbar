package net_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"

	"github.com/stretchr/testify/require"

	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

const aliasHost = "example.com"

type aliasDialer struct {
	target string
	dialer net.Dialer
}

func (a *aliasDialer) everything(
	ctx context.Context,
	network string,
	_ string,
) (
	conn net.Conn,
	err error,
) {
	return a.dialer.DialContext(ctx, network, a.target)
}

func (a *aliasDialer) dial(
	ctx context.Context,
	network string,
	addr string,
) (
	conn net.Conn,
	err error,
) {
	if strings.HasPrefix(addr, aliasHost+":") {
		addr = a.target
	}
	return a.dialer.DialContext(ctx, network, addr)
}

func echo(
	w http.ResponseWriter,
	r *http.Request,
) {
	body, _ := io.ReadAll(r.Body)
	w.Header().Set("X-Seen", r.Header.Get("X-Token"))
	w.WriteHeader(http.StatusTeapot)
	_, _ = w.Write(append([]byte(r.Method+":"), body...))
}

func serve(
	w http.ResponseWriter,
	r *http.Request,
) {
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	_, _ = w.Write([]byte(r.URL.Query().Get("body") + strings.Repeat("x", size)))
}

func hang(
	_ http.ResponseWriter,
	r *http.Request,
) {
	<-r.Context().Done()
}

func quiet() (
	logger *slog.Logger,
) {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newFetcher(
	srv *httptest.Server,
) (
	fetcher brokernet.Fetcher,
	logs *bytes.Buffer,
) {
	logs = &bytes.Buffer{}
	return brokernet.New(transportOf(srv), listening{}, system.NewClock(), slog.New(slog.NewTextHandler(logs, nil))), logs
}

type listening []netip.AddrPort

func (l listening) Listening() (
	[]netip.AddrPort,
	error,
) {
	return l, nil
}

func transportOf(
	srv *httptest.Server,
) (
	transport *http.Transport,
) {
	transport, _ = srv.Client().Transport.(*http.Transport)
	return transport
}

func hostOf(
	t *testing.T,
	srv *httptest.Server,
) (
	host string,
) {
	t.Helper()
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	return u.Hostname()
}

func portOf(
	t *testing.T,
	srv *httptest.Server,
) (
	port string,
) {
	t.Helper()
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	return u.Port()
}

func newAliasFetcher(
	front *httptest.Server,
	landing *httptest.Server,
) (
	fetcher brokernet.Fetcher,
) {
	pool := x509.NewCertPool()
	pool.AddCert(front.Certificate())
	pool.AddCert(landing.Certificate())
	dialer := &aliasDialer{target: strings.TrimPrefix(front.URL, "https://")}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
		DialContext:     dialer.dial,
	}
	return brokernet.New(transport, listening{}, system.NewClock(), quiet())
}

func fuzzFetch(
	fetcher brokernet.Fetcher,
) func(t *testing.T, method, raw string) {
	return func(
		t *testing.T,
		method string,
		raw string,
	) {
		t.Helper()
		_, err := fetcher.Fetch(context.Background(), fetch.Request{Method: method, URL: raw, Hosts: []string{"a.test"}})
		if err != nil {
			return
		}
		parsed, parseErr := url.Parse(raw)
		require.NoError(t, parseErr)
		require.Equal(t, "https", parsed.Scheme)
		require.Equal(t, "a.test", strings.ToLower(parsed.Hostname()))
	}
}

func TestFetchRoundTrip(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(echo))
	defer srv.Close()
	fetcher, _ := newFetcher(srv)

	got, err := fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodPost,
		URL:    srv.URL + "/echo",
		Header: http.Header{"X-Token": {"abc"}},
		Body:   []byte("ping"),
		Hosts:  []string{hostOf(t, srv)},
	})

	require.NoError(t, err)
	require.Equal(t, http.StatusTeapot, got.Status)
	require.Equal(t, "abc", got.Header.Get("X-Seen"))
	require.Equal(t, "POST:ping", string(got.Body))
}

func TestFetchLogsOnlyMethodHostPathStatus(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(serve))
	defer srv.Close()
	fetcher, logs := newFetcher(srv)

	_, err := fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodGet,
		URL:    srv.URL + "/p/q?body=secret-body&token=s3cret",
		Header: http.Header{"Authorization": {"Bearer s3cret"}},
		Hosts:  []string{hostOf(t, srv)},
	})

	require.NoError(t, err)
	line := logs.String()
	require.Contains(t, line, "method=GET")
	require.Contains(t, line, "host=127.0.0.1")
	require.Contains(t, line, "path=/p/q")
	require.Contains(t, line, "status=200")
	require.NotContains(t, line, "s3cret")
	require.NotContains(t, line, "secret-body")
}

func TestFetchRefusals(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	plain := httptest.NewServer(http.NotFoundHandler())
	defer plain.Close()
	fetcher, _ := newFetcher(srv)
	granted := []string{hostOf(t, srv)}
	tests := []struct {
		name string
		req  fetch.Request
	}{
		{name: "ungranted host", req: fetch.Request{Method: http.MethodGet, URL: srv.URL, Hosts: []string{"other.test"}}},
		{name: "no grants", req: fetch.Request{Method: http.MethodGet, URL: srv.URL}},
		{name: "plain http", req: fetch.Request{Method: http.MethodGet, URL: plain.URL, Hosts: granted}},
		{name: "timeout past cap", req: fetch.Request{Method: http.MethodGet, URL: srv.URL, Hosts: granted, Timeout: quota.MaxFetchTimeout + time.Second}},
		{name: "bad method", req: fetch.Request{Method: "BAD METHOD", URL: srv.URL, Hosts: granted}},
		{name: "request body too large", req: fetch.Request{Method: http.MethodPost, URL: srv.URL, Hosts: granted, Body: make([]byte, quota.FetchBodyMax+1)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fetcher.Fetch(context.Background(), tt.req)

			require.ErrorIs(t, err, fault.ErrInvalid)
		})
	}
}

func TestFetchBodyLimit(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(serve))
	defer srv.Close()
	fetcher, _ := newFetcher(srv)
	tests := []struct {
		name     string
		size     int
		err      error
		wantSize int
	}{
		{name: "at the limit", size: quota.FetchBodyMax, wantSize: quota.FetchBodyMax},
		{name: "past the limit", size: quota.FetchBodyMax + 1, err: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fetcher.Fetch(context.Background(), fetch.Request{
				Method: http.MethodGet,
				URL:    srv.URL + "/?size=" + strconv.Itoa(tt.size),
				Hosts:  []string{hostOf(t, srv)},
			})

			require.ErrorIs(t, err, tt.err)
			require.Len(t, got.Body, tt.wantSize)
		})
	}
}

func TestFetchRedirects(t *testing.T) {
	landing := httptest.NewTLSServer(http.HandlerFunc(serve))
	defer landing.Close()
	front := httptest.NewTLSServer(http.RedirectHandler(landing.URL+"/?body=landed", http.StatusFound))
	defer front.Close()
	fetcher := newAliasFetcher(front, landing)
	tests := []struct {
		name  string
		hosts []string
		err   error
		body  string
	}{
		{name: "redirect to granted host", hosts: []string{aliasHost, hostOf(t, landing)}, body: "landed"},
		{name: "redirect to ungranted host", hosts: []string{aliasHost}, err: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fetcher.Fetch(context.Background(), fetch.Request{
				Method: http.MethodGet,
				URL:    "https://" + aliasHost + ":" + portOf(t, front),
				Hosts:  tt.hosts,
			})

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.body, string(got.Body))
		})
	}
}

func TestFetchFollowsAnyRedirectWithTheAnyGrant(t *testing.T) {
	landing := httptest.NewServer(http.HandlerFunc(serve))
	defer landing.Close()
	front := httptest.NewTLSServer(http.RedirectHandler(landing.URL+"/?body=landed", http.StatusFound))
	defer front.Close()
	fetcher, _ := newFetcher(front)

	got, err := fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodGet,
		URL:    front.URL,
		Hosts:  []string{fetch.AnyHost},
	})

	require.NoError(t, err)
	require.Equal(t, "landed", string(got.Body))
}

func TestFetchLeavesHeaderKeysBehindOnAnotherHost(t *testing.T) {
	landing := httptest.NewTLSServer(http.HandlerFunc(echo))
	defer landing.Close()
	front := httptest.NewTLSServer(http.RedirectHandler(landing.URL, http.StatusFound))
	defer front.Close()
	fetcher := newAliasFetcher(front, landing)

	got, err := fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodPost,
		URL:    "https://" + aliasHost + ":" + portOf(t, front),
		Header: http.Header{"X-Token": {"abc"}},
		Body:   []byte("ping"),
		Hosts:  []string{aliasHost, hostOf(t, landing)},
	})

	require.NoError(t, err)
	require.Equal(t, "GET:", string(got.Body))
	require.Empty(t, got.Header.Get("X-Seen"))
}

func TestFetchNeverSendsABodyToAnotherHost(t *testing.T) {
	landing := httptest.NewTLSServer(http.HandlerFunc(func(
		_ http.ResponseWriter,
		r *http.Request,
	) {
		t.Errorf("the body travelled to %s", r.Host)
	}))
	defer landing.Close()
	plain := httptest.NewServer(landing.Config.Handler)
	defer plain.Close()
	tests := []struct {
		name   string
		status int
		to     string
	}{
		{name: "307", status: http.StatusTemporaryRedirect, to: landing.URL},
		{name: "308", status: http.StatusPermanentRedirect, to: landing.URL},
		{name: "https to http", status: http.StatusTemporaryRedirect, to: plain.URL},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			front := httptest.NewTLSServer(http.RedirectHandler(tt.to, tt.status))
			defer front.Close()
			fetcher := newAliasFetcher(front, landing)

			_, err := fetcher.Fetch(context.Background(), fetch.Request{
				Method: http.MethodPost,
				URL:    "https://" + aliasHost + ":" + portOf(t, front),
				Body:   []byte("refresh_token=abc"),
				Hosts:  []string{fetch.AnyHost},
			})

			var invalid fault.Invalid
			require.ErrorAs(t, err, &invalid)
			require.Equal(t, "a redirect to another host would take the request body, which may hold a key, along", invalid.Reason)
		})
	}
}

func TestFetchSendsTheBodyAgainOnTheSameHost(t *testing.T) {
	routes := http.NewServeMux()
	routes.Handle("/old", http.RedirectHandler("/new", http.StatusTemporaryRedirect))
	routes.HandleFunc("/new", echo)
	srv := httptest.NewTLSServer(routes)
	defer srv.Close()
	fetcher, _ := newFetcher(srv)

	got, err := fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodPost,
		URL:    srv.URL + "/old",
		Body:   []byte("ping"),
		Hosts:  []string{hostOf(t, srv)},
	})

	require.NoError(t, err)
	require.Equal(t, "POST:ping", string(got.Body))
}

func TestFetchTimeout(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(hang))
	defer srv.Close()
	fetcher, _ := newFetcher(srv)

	_, err := fetcher.Fetch(context.Background(), fetch.Request{
		Method:  http.MethodGet,
		URL:     srv.URL,
		Hosts:   []string{hostOf(t, srv)},
		Timeout: time.Nanosecond,
	})

	require.ErrorIs(t, err, fault.ErrTimeout)
}

func TestFetchUnreachable(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	fetcher, _ := newFetcher(srv)
	host := hostOf(t, srv)
	target := srv.URL
	srv.Close()

	_, err := fetcher.Fetch(context.Background(), fetch.Request{
		Method: http.MethodGet,
		URL:    target,
		Hosts:  []string{host},
	})

	require.ErrorIs(t, err, fault.ErrUnavailable)
}

func FuzzFetch(f *testing.F) {
	for _, seed := range []string{"https://a.test/x", "http://a.test/", "https://b.test", "https://a.test@b.test", "::", ""} {
		f.Add(http.MethodGet, seed)
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(serve))
	f.Cleanup(srv.Close)
	transport := transportOf(srv).Clone()
	transport.TLSClientConfig.ServerName = aliasHost
	dialer := &aliasDialer{target: strings.TrimPrefix(srv.URL, "https://")}
	transport.DialContext = dialer.everything
	f.Fuzz(fuzzFetch(brokernet.New(transport, listening{}, system.NewClock(), quiet())))
}

type firedClock struct {
	armed chan func()
}

func (firedClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (c firedClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	c.armed <- fire
	return time.NewTimer(delay)
}

func TestFetchEndsWhenTheGivenClockReachesItsLimit(t *testing.T) {
	entered := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(
		_ http.ResponseWriter,
		r *http.Request,
	) {
		close(entered)
		<-r.Context().Done()
	}))
	defer srv.Close()
	held := firedClock{armed: make(chan func(), 1)}
	fetcher := brokernet.New(transportOf(srv), listening{}, held, quiet())
	go func() {
		expire := <-held.armed
		<-entered
		expire()
	}()

	_, err := fetcher.Fetch(t.Context(), fetch.Request{Method: http.MethodGet, URL: srv.URL, Hosts: []string{hostOf(t, srv)}})

	require.ErrorIs(t, err, fault.ErrTimeout)
}

func (firedClock) After(
	time.Duration,
) <-chan time.Time {
	return nil
}
