package internal

import (
	"bufio"
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime/pprof"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/tlsid"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	operationcall "github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/internal/silent"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestRun_CancelledContext_Returns(t *testing.T) {
	c, err := New(
		context.Background(),
		"tcp://127.0.0.1:0",
		nil,
		option.WithHomeDir(t.TempDir()),
	)
	require.NoError(t, err)
	t.Cleanup(c.Close)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = c.Run(ctx)
	assert.NoError(t, err)
}

func TestRegression_Run_StopsWithoutAnErrorWhileAConnectionHasSentNothing(t *testing.T) {
	c, err := New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(t.TempDir()))
	require.NoError(t, err)
	t.Cleanup(c.Close)
	address := strings.TrimPrefix(c.Address(), "tcp://")
	silent, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", address)
	require.NoError(t, err)
	t.Cleanup(func() { _ = silent.Close() })
	_, answered := dialAndRequest(t, address, "/")
	resp, err := http.ReadResponse(answered, nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.NoError(t, c.Run(ctx))

	require.NoError(t, silent.SetReadDeadline(time.Now().Add(10*time.Second)))
	_, err = silent.Read(make([]byte, 1))
	assert.ErrorIs(t, err, io.EOF, "the silent connection must be closed")
}

func TestRun_ServesOnlyTheRunnerHookRouteOnALoopbackPort(t *testing.T) {
	root := t.TempDir()
	c, err := New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(root))
	require.NoError(t, err)
	t.Cleanup(c.Close)
	url, err := hookurl.Read(root)
	require.NoError(t, err, "the daemon publishes where hooks are served")
	require.True(t, strings.HasPrefix(url, "http://127.0.0.1:"), url)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	fetch := func(
		method string,
		target string,
		payload io.Reader,
	) string {
		req, err := http.NewRequestWithContext(ctx, method, target, payload)
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		b, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		return string(b)
	}
	assert.Contains(t, fetch(http.MethodPost, url+"/v1/spaces/p/runners/seg/hooks/claude/tool_pre", strings.NewReader("{}")),
		"invalid runner token", "the real router, not the gate, answered")
	assert.Equal(t, "404 page not found\n", fetch(http.MethodGet, url+"/v1/spaces", nil),
		"the gate refuses the rest of the API")
}

func TestRegression_DeviceAccess_OpenPairRevokeCloseReopen(t *testing.T) {
	h := testutil.FixtureHome(t)
	sock := testutil.ShortSocket(t)
	c, err := New(context.Background(), "unix://"+sock, nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	t.Cleanup(c.Close)
	d := &device{t: t, local: testutil.UnixClient(t, sock), port: freePort(t)}
	d.tls = &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	t.Cleanup(d.tls.CloseIdleConnections)

	var st accessBody
	d.local200(http.MethodGet, "/v1/access", "", &st)
	require.False(t, st.Enabled, "nothing listens until the owner turns it on")
	require.NotEmpty(t, st.Fingerprint, "the daemon's identity is known while it is closed")
	code, _ := d.do(d.local, "http://daemon", http.MethodPost, "/v1/pair/code", "", "")
	assert.Equal(t, http.StatusConflict, code, "no code while no device can reach the daemon")

	d.local200(http.MethodPut, "/v1/access", `{"enabled":true,"address":"0.0.0.0:`+d.port+`"}`, &st)
	require.True(t, st.Enabled)
	conn, err := d.dial()
	require.NoError(t, err)
	assert.Equal(t, st.Fingerprint, tlsid.FingerprintOf(conn.ConnectionState().PeerCertificates[0].Raw))
	require.NoError(t, conn.Close())

	var minted struct {
		Code      string `json:"code"`
		ExpiresAt string `json:"expiresAt"`
	}
	d.local200(http.MethodPost, "/v1/pair/code", "", &minted)
	status, raw := d.remote(http.MethodPost, "/v1/pair", "", `{"code":"`+minted.Code+`","name":"phone"}`)
	require.Equal(t, http.StatusOK, status, string(raw))
	var paired struct{ Token, ClientID string }
	d.decode(raw, &paired)
	status, _ = d.remote(http.MethodGet, "/v1/clients", "", "")
	assert.Equal(t, http.StatusUnauthorized, status, "a device without its token is refused")

	status, raw = d.remote(http.MethodGet, "/v1/clients", paired.Token, "")
	require.Equal(t, http.StatusOK, status, string(raw))
	assert.Contains(t, string(raw), "phone")
	status, _ = d.remote(http.MethodPost, "/v1/pair/code", paired.Token, "")
	assert.Equal(t, http.StatusOK, status, "a paired device can add another device")
	status, _ = d.remote(http.MethodGet, "/v1/access", paired.Token, "")
	assert.Equal(t, http.StatusOK, status, "a paired device can read the status")
	status, _ = d.remote(http.MethodPut, "/v1/access", paired.Token, `{"enabled":false}`)
	assert.Equal(t, http.StatusForbidden, status, "only the owner turns device connections off")

	d.local200(http.MethodPut, "/v1/access", `{"enabled":false}`, &st)
	assert.False(t, st.Enabled)
	_, err = d.dial()
	require.Error(t, err, "the port is closed")
	var clients []struct{ ID string }
	d.local200(http.MethodGet, "/v1/clients", "", &clients)
	require.Len(t, clients, 1, "turning it off keeps paired devices paired")

	d.local200(http.MethodPut, "/v1/access", `{"enabled":true,"address":"0.0.0.0:`+d.port+`"}`, &st)
	status, raw = d.remote(http.MethodGet, "/v1/clients", paired.Token, "")
	assert.Equal(t, http.StatusOK, status, "the same token works again: "+string(raw))

	d.local200(http.MethodDelete, "/v1/clients/"+paired.ClientID, "", nil)
	status, _ = d.remote(http.MethodGet, "/v1/clients", paired.Token, "")
	assert.Equal(t, http.StatusUnauthorized, status, "revoking a device ends its access")
}

type pairedDevice struct{ Token, ClientID string }

func (d *device) pair(
	held string,
) (paired pairedDevice) {
	d.t.Helper()
	var minted struct{ Code string }
	d.local200(http.MethodPost, "/v1/pair/code", "", &minted)
	status, raw := d.remote(http.MethodPost, "/v1/pair", held, `{"code":"`+minted.Code+`","name":"phone"}`)
	require.Equal(d.t, http.StatusOK, status, string(raw))
	d.decode(raw, &paired)
	return paired
}

func (d *device) admits(
	paired pairedDevice,
) bool {
	d.t.Helper()
	status, _ := d.remote(http.MethodGet, "/v1/spaces", paired.Token, "")
	return status == http.StatusOK
}

func (d *device) listed() (ids []string) {
	d.t.Helper()
	var clients []struct {
		ID        string
		RevokedAt *string
	}
	d.local200(http.MethodGet, "/v1/clients", "", &clients)
	for _, client := range clients {
		if client.RevokedAt == nil {
			ids = append(ids, client.ID)
		}
	}
	return ids
}

func TestRegression_DeviceAccess_ADeviceThatPairsAgainTakesItsOwnPlace(t *testing.T) {
	h := testutil.FixtureHome(t)
	sock := testutil.ShortSocket(t)
	c, err := New(context.Background(), "unix://"+sock, nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	t.Cleanup(c.Close)
	d := &device{t: t, local: testutil.UnixClient(t, sock), port: freePort(t)}
	d.tls = &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	t.Cleanup(d.tls.CloseIdleConnections)
	d.local200(http.MethodPut, "/v1/access", `{"enabled":true,"address":"0.0.0.0:`+d.port+`"}`, nil)

	tablet, phone := d.pair(""), d.pair("")
	lost := d.pair(phone.Token)
	require.True(t, d.admits(phone), "the old key works while the new one never arrived")

	unkept := d.pair(phone.Token)
	status, _ := d.remote(http.MethodDelete, "/v1/clients/"+unkept.ClientID, unkept.Token, "")
	require.Equal(t, http.StatusOK, status)
	require.True(t, d.admits(phone), "the old key works after the new one was given back")

	again := d.pair(phone.Token)
	require.True(t, d.admits(again))

	assert.ElementsMatch(t, []string{tablet.ClientID, again.ClientID}, d.listed(), "one entry for each device")
	assert.False(t, d.admits(phone), "the replaced key opens nothing")
	assert.False(t, d.admits(lost), "a key that never arrived opens nothing")
	assert.True(t, d.admits(tablet), "another device keeps its key")
}

func TestRegression_DeviceAccess_SurvivesARestart(t *testing.T) {
	h := testutil.FixtureHome(t)
	port := freePort(t)
	boot := func() (
		*device,
		func(),
	) {
		sock := testutil.ShortSocket(t)
		c, err := New(context.Background(), "unix://"+sock, nil, option.WithHomeDir(h.Root()))
		require.NoError(t, err)
		return &device{t: t, local: testutil.UnixClient(t, sock), port: port}, c.Close
	}

	first, closeFirst := boot()
	var st accessBody
	first.local200(http.MethodPut, "/v1/access", `{"enabled":true,"address":"0.0.0.0:`+port+`"}`, &st)
	require.True(t, st.Enabled)
	closeFirst()

	second, closeSecond := boot()
	t.Cleanup(closeSecond)
	second.local200(http.MethodGet, "/v1/access", "", &st)
	assert.True(t, st.Enabled)
}

func TestRun_ServeError_SurfacesNotHangs(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	require.NoError(t, ln.Close())

	c := newServing(t, &http.Server{Handler: http.NewServeMux()}, ln)

	done := make(chan error, 1)
	go func() { done <- c.Run(context.Background()) }()

	require.Error(t, <-done, "Run must surface the Serve failure instead of swallowing it")
}

func TestRun_ServesEveryListener(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "cb")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "d.sock")
	unixLn, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", sock)
	require.NoError(t, err)
	t.Cleanup(func() { _ = unixLn.Close() })
	tcpLn, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	c := newServing(t, &http.Server{Handler: http.HandlerFunc(respondOK)}, unixLn, tcpLn)
	done := make(chan error, 1)
	go func() { done <- c.Run(context.Background()) }()

	overUnix := &http.Client{Transport: &http.Transport{
		DialContext: dialUnix(sock),
	}}
	t.Cleanup(overUnix.CloseIdleConnections)
	overTCP := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(overTCP.CloseIdleConnections)

	assert.Equal(t, "ok", get(t, overUnix, "http://daemon/"), "the local unix socket must be served")
	assert.Equal(t, "ok", get(t, overTCP, "http://"+tcpLn.Addr().String()+"/"), "the TCP bind must be served")

	require.NoError(t, tcpLn.Close())
	require.Error(t, <-done, "a failure on the second listener must surface from Run too")
}

func TestRun_ClosesAnIdleKeepAliveConnection(t *testing.T) {
	tcpLn, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	c := newServing(t, newHTTPServer(http.HandlerFunc(echoOrOK), 50*time.Millisecond), tcpLn)
	done := make(chan error, 1)
	go func() { done <- c.Run(context.Background()) }()
	t.Cleanup(func() {
		_ = tcpLn.Close()
		<-done
	})

	hijacked, hijackedReader := dialAndRequest(t, tcpLn.Addr().String(), "/hijack")
	line, err := hijackedReader.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "hijacked\n", line)

	idle, idleReader := dialAndRequest(t, tcpLn.Addr().String(), "/")
	resp, err := http.ReadResponse(idleReader, nil)
	require.NoError(t, err)
	_, err = io.Copy(io.Discard, resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.False(t, resp.Close, "the response must keep the connection alive")
	require.NoError(t, idle.SetReadDeadline(time.Now().Add(10*time.Second)))
	_, err = idleReader.ReadByte()
	require.ErrorIs(t, err, io.EOF, "the server must close a keep-alive connection left idle")

	_, err = io.WriteString(hijacked, "still here\n")
	require.NoError(t, err)
	line, err = hijackedReader.ReadString('\n')
	require.NoError(t, err, "a hijacked connection must outlive the idle timeout")
	assert.Equal(t, "still here\n", line)
}

func respondOK(
	w http.ResponseWriter,
	_ *http.Request,
) {
	_, _ = io.WriteString(w, "ok")
}

func dialUnix(
	sock string,
) func(context.Context, string, string) (net.Conn, error) {
	return func(
		ctx context.Context,
		_ string,
		_ string,
	) (
		net.Conn,
		error,
	) {
		return (&net.Dialer{}).DialContext(ctx, "unix", sock)
	}
}

func echoOrOK(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/hijack" {
		_, _ = io.WriteString(w, "ok")
		return
	}
	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	_, _ = rw.WriteString("hijacked\n")
	for rw.Flush() == nil {
		line, err := rw.ReadString('\n')
		if err != nil {
			return
		}
		_, _ = rw.WriteString(line)
	}
}

func dialAndRequest(
	t *testing.T,
	addr string,
	path string,
) (
	conn net.Conn,
	reader *bufio.Reader,
) {
	t.Helper()
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	_, err = io.WriteString(conn, "GET "+path+" HTTP/1.1\r\nHost: daemon\r\n\r\n")
	require.NoError(t, err)
	return conn, bufio.NewReader(conn)
}

func get(
	t *testing.T,
	client *http.Client,
	url string,
) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(body)
}

func TestClose_ReleasesTheHomeLock(t *testing.T) {
	for name, layout := range map[string]string{"serving": "", "halted": "9\n"} {
		t.Run(name, func(t *testing.T) {
			closeAndReopen(t, layout)
		})
	}
}

func closeAndReopen(
	t *testing.T,
	layout string,
) {
	t.Helper()
	h := testutil.FixtureHome(t)
	if layout != "" {
		testutil.WriteFile(t, h, "LAYOUT", layout)
	}
	c, err := New(t.Context(), "unix://"+testutil.ShortSocket(t), nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)

	c.Close()

	again, err := New(t.Context(), "unix://"+testutil.ShortSocket(t), nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	again.Close()
}

func TestClose_SecondCloseIsANoOp(t *testing.T) {
	h := testutil.FixtureHome(t)
	c, err := New(t.Context(), "unix://"+testutil.ShortSocket(t), nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	warnings := testutil.CaptureLog(t, func(r slog.Record) bool { return r.Message == "internal: close" })

	c.Close()
	c.Close()

	assert.Empty(t, warnings)
}

func TestClose_ClosesOnlyWhatWasBuilt(t *testing.T) {
	tests := map[string]struct {
		built []string
		want  []string
	}{
		"nothing built":  {built: nil, want: nil},
		"two built":      {built: []string{"adapter", "bus"}, want: []string{"close bus", "close adapter"}},
		"closed once":    {built: []string{"adapter"}, want: []string{"close adapter"}},
		"every step too": {built: []string{"one", "two", "three"}, want: []string{"close three", "close two", "close one"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			j := &journal{}
			c := &Container{exposure: exposure.New(exposure.Config{}), server: &http.Server{}, stack: openedStack(t, j.steps(tc.built...)...)}

			c.Close()
			c.Close()

			assert.Equal(t, tc.want, j.closes())
		})
	}
}

func TestRun_ShutsDownHTTPThenEnginesInReverse(t *testing.T) {
	j := &journal{}
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	c := newServing(t, &http.Server{Handler: http.NewServeMux()}, ln)
	probe := func(ctx context.Context) error {
		conn, dialErr := (&net.Dialer{}).DialContext(ctx, "tcp", ln.Addr().String())
		if dialErr == nil {
			_ = conn.Close()
			j.events = append(j.events, "close probe: http still serving")
		}
		return nil
	}
	c.stack = openedStack(t, append(j.steps("adapter", "bus", "extension"), stack.Step{Name: "probe", Open: closing(probe)})...)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+ln.Addr().String(), nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.NoError(t, c.Run(ctx))

	assert.Equal(t, []string{"close extension", "close bus", "close adapter"}, j.closes())
	assert.NotContains(t, j.events, "close probe: http still serving")
}

func TestRun_ReturnsEveryEngineCloseFailure(t *testing.T) {
	j := &journal{}
	c := newServing(t, &http.Server{Handler: http.NewServeMux()})
	c.stack = openedStack(t, append(j.steps("adapter", "bus"), stack.Step{Name: "failing", Open: closing(failClose)})...)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := c.Run(ctx)

	require.ErrorIs(t, err, errStepFailed)
	assert.Equal(t, []string{"close bus", "close adapter"}, j.closes())
}

func TestRun_LeavesNoServingGoroutineBehind(t *testing.T) {
	c := newServing(t, &http.Server{Handler: http.NewServeMux()})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.NoError(t, c.Run(ctx))

	require.Eventually(t, func() bool {
		var dump strings.Builder
		require.NoError(t, pprof.Lookup("goroutine").WriteTo(&dump, 1))
		return !strings.Contains(dump.String(), "(*Container).serve")
	}, 5*time.Second, 10*time.Millisecond)
}

func openedStack(
	t *testing.T,
	steps ...stack.Step,
) *stack.Stack {
	t.Helper()
	s, err := stack.Open(t.Context(), stack.Env{}, steps)
	require.NoError(t, err)
	return s
}

func newServing(
	t *testing.T,
	server *http.Server,
	listeners ...net.Listener,
) (
	c *Container,
) {
	t.Helper()
	hooks, err := hooklistener.Listen(context.Background(), http.NewServeMux(), noPublish{})
	require.NoError(t, err)
	c = &Container{
		exposure:  exposure.New(exposure.Config{}),
		server:    server,
		silent:    silent.Watch(server),
		listeners: listeners,
		serveErr:  make(chan error, len(listeners)+1),
		hooks:     hooks,
	}
	s, err := stack.Open(t.Context(), stack.Env{}, []stack.Step{{Name: "hooks", Open: func(
		_ context.Context,
		_ stack.Env,
		in stack.Layers,
	) (
		stack.Layers,
		stack.Closer,
		error,
	) {
		return in, func(context.Context) error { return hooks.Close() }, nil
	}}})
	require.NoError(t, err)
	c.stack = s
	for _, ln := range listeners {
		c.serve(func() error { return server.Serve(ln) })
	}
	t.Cleanup(c.Close)
	return c
}

type noPublish struct{}

func (noPublish) Publish(
	string,
) error {
	return nil
}

const (
	keptThread    = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d201"
	refusedThread = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d202"
	missingID     = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d203"
	customAgent   = "mine"
	brokenAgent   = "broken"

	blockedDescriptor = "id: broken\nruntime: [unterminated\n"
)

type rebooted struct {
	*device
	home  home.Home
	root  string
	space string
	stop  func()
}

func (r *rebooted) boot() {
	r.t.Helper()
	sock := testutil.ShortSocket(r.t)
	c, err := New(r.t.Context(), "unix://"+sock, nil, option.WithHomeDir(r.home.Root()))
	require.NoError(r.t, err, "the daemon starts")
	r.device, r.stop = &device{t: r.t, local: testutil.UnixClient(r.t, sock)}, c.Close
	r.t.Cleanup(c.Close)
}

func (r *rebooted) restart() {
	r.t.Helper()
	r.stop()
	r.boot()
}

func (r *rebooted) describe(
	id string,
	content string,
) {
	r.t.Helper()
	testutil.WriteFile(r.t, r.home, filepath.Join("descriptors", id+".yaml"), content)
}

func (r *rebooted) create(
	space string,
	body map[string]any,
) (
	status int,
	raw []byte,
) {
	r.t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(r.t, err)
	return r.do(r.local, "http://daemon", http.MethodPost, "/v1/spaces/"+space+"/threads", "", string(encoded))
}

func (r *rebooted) threads() (ids []string) {
	r.t.Helper()
	var listed []struct {
		ID string `json:"id"`
	}
	r.local200(http.MethodGet, "/v1/spaces/"+r.space+"/threads", "", &listed)
	for _, thread := range listed {
		ids = append(ids, thread.ID)
	}
	return ids
}

func (r *rebooted) operation(id string) *operationBody {
	r.t.Helper()
	var listed []operationBody
	r.local200(http.MethodGet, "/v1/operations", "", &listed)
	at := slices.IndexFunc(listed, func(op operationBody) bool { return op.ID == id })
	require.GreaterOrEqual(r.t, at, 0, "the operation is kept with its reason")
	return &listed[at]
}

type operationBody struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func homeWithOneThread(t *testing.T) (r *rebooted) {
	t.Helper()
	r = &rebooted{device: &device{t: t}, home: testutil.FixtureHome(t), root: t.TempDir()}
	r.describe(customAgent, uninstalledAgent(t, customAgent))
	r.boot()
	var space struct {
		ID string `json:"id"`
	}
	status, raw := r.do(r.local, "http://daemon", http.MethodPost, "/v1/spaces", "", `{"name":"space","path":"`+r.root+`"}`)
	require.Equal(t, http.StatusCreated, status, string(raw))
	r.decode(raw, &space)
	r.space = space.ID
	status, raw = r.create(r.space, map[string]any{"id": keptThread, "provider": customAgent})
	require.Equal(t, http.StatusCreated, status, string(raw))
	return r
}

func uninstalledAgent(
	t *testing.T,
	id string,
) string {
	t.Helper()
	source, found := descriptor.New("").EmbeddedSource("claude")
	require.True(t, found)
	renamed := strings.Replace(string(source.Raw), "id: claude\n", "id: "+id+"\n", 1)
	return strings.ReplaceAll(renamed, "cmd: claude\n", "cmd: crowbar-no-such-cli\n")
}

func TestRegression_Boot_StartsAfterACreateThatWasRefused(t *testing.T) {
	footers := []map[string]any{{"ext": "ghost", "submit": "ghost.submit"}}
	tests := []struct {
		name   string
		space  string
		body   map[string]any
		status int
	}{
		{name: "an unknown permission level", body: map[string]any{"provider": customAgent, "permissionLevel": "none-such"}, status: http.StatusBadRequest},
		{name: "an unknown agent", body: map[string]any{"provider": "ghost"}, status: http.StatusUnprocessableEntity},
		{name: "a blocked descriptor", body: map[string]any{"provider": brokenAgent}, status: http.StatusUnprocessableEntity},
		{name: "a missing folder", body: map[string]any{"provider": customAgent, "folder": missingID}, status: http.StatusNotFound},
		{name: "a missing parent thread", body: map[string]any{"provider": customAgent, "parentThreadId": missingID}, status: http.StatusNotFound},
		{name: "an undeclared footer", body: map[string]any{"provider": customAgent, "footers": footers}, status: http.StatusBadRequest},
		{name: "an unknown surface", body: map[string]any{"provider": customAgent, "surface": "none-such"}, status: http.StatusBadRequest},
		{name: "a space that is gone", space: missingID, body: map[string]any{"provider": customAgent}, status: http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := homeWithOneThread(t)
			r.describe(brokenAgent, blockedDescriptor)
			tc.body["id"] = refusedThread

			status, raw := r.create(cmp.Or(tc.space, r.space), tc.body)

			require.Equal(t, tc.status, status, string(raw))
			assert.NotContains(t, r.open(), refusedThread, "the refusal leaves no open operation")
			r.restart()
			assert.Equal(t, []string{keptThread}, r.threads())
			assert.NotContains(t, r.open(), refusedThread)
		})
	}
}

func TestRegression_Boot_ClosesACreateThatCanNoLongerBeCarriedOut(t *testing.T) {
	tests := []struct {
		name   string
		space  string
		folder string
		intent string
		reason string
	}{
		{name: "an unknown permission level", intent: `{"provider":"mine","permissionLevel":"none-such"}`, reason: "permission level"},
		{name: "an agent removed since", intent: `{"provider":"ghost"}`, reason: "removed"},
		{name: "a descriptor blocked since", intent: `{"provider":"broken"}`, reason: "descriptor"},
		{name: "a folder that is gone", folder: missingID, intent: `{"provider":"mine","folder":"` + missingID + `"}`, reason: "no such folder"},
		{name: "a parent thread that is gone", intent: `{"provider":"mine","parentThreadId":"` + missingID + `"}`, reason: "That is no longer there."},
		{name: "a space that is gone", space: missingID, intent: `{"provider":"mine"}`, reason: "not found"},
		{name: "an unreadable intent", intent: `{"provider":7}`, reason: "intent"},
		{name: "no intent", reason: "intent"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := homeWithOneThread(t)
			r.describe(brokenAgent, blockedDescriptor)
			r.interrupted(fact.Subject{Space: cmp.Or(tc.space, r.space), Folder: tc.folder, Thread: refusedThread}, tc.intent)

			r.boot()

			assert.Equal(t, []string{keptThread}, r.threads())
			closed := r.operation(refusedThread)
			assert.Equal(t, string(domainoperation.Cancelled), closed.State)
			require.NotNil(t, closed.Error, "it keeps its reason")
			assert.Contains(t, closed.Error.Message, tc.reason)
			r.restart()
			assert.Equal(t, []string{keptThread}, r.threads())
		})
	}
}

func TestRegression_Boot_ShowsACreateItCanStillCarryOut(t *testing.T) {
	r := homeWithOneThread(t)
	r.interrupted(fact.Subject{Space: r.space, Thread: refusedThread}, `{"provider":"mine","prompt":"hello"}`)

	r.boot()

	assert.ElementsMatch(t, []string{keptThread, refusedThread}, r.threads())
}

func TestRegression_Create_TakesACorrectedRequestUnderTheSameID(t *testing.T) {
	r := homeWithOneThread(t)
	status, raw := r.create(r.space, map[string]any{"id": refusedThread, "provider": customAgent, "permissionLevel": "none-such"})
	require.Equal(t, http.StatusBadRequest, status, string(raw))

	status, raw = r.create(r.space, map[string]any{"id": refusedThread, "provider": customAgent})

	require.Equal(t, http.StatusCreated, status, string(raw))
	assert.Equal(t, string(domainoperation.Succeeded), r.operation(refusedThread).State)
	r.restart()
	assert.ElementsMatch(t, []string{keptThread, refusedThread}, r.threads())
}

func (r *rebooted) open() (ids []string) {
	r.t.Helper()
	var listed []operationBody
	r.local200(http.MethodGet, "/v1/operations", "", &listed)
	for _, op := range listed {
		if domainoperation.State(op.State).Open() || domainoperation.State(op.State).Retryable() {
			ids = append(ids, op.ID)
		}
	}
	return ids
}

func (r *rebooted) offline(
	change func(repos *dependency.Repositories) error,
) {
	r.t.Helper()
	r.stop()
	adapters, err := adapter.New(adapter.WithHomeDir(r.home.Root()))
	require.NoError(r.t, err)
	repos, err := dependency.NewRepositories(r.t.Context(), adapters, stillClock{})
	require.NoError(r.t, err)
	require.NoError(r.t, change(repos))
	repos.Close()
	require.NoError(r.t, adapters.Close())
}

func (r *rebooted) interrupted(
	subject fact.Subject,
	intent string,
) {
	r.t.Helper()
	spec := fact.Spec{ID: subject.Thread.String(), Kind: domainoperation.ThreadCreate, Label: "New thread", Subject: subject}
	if intent != "" {
		spec.Intent = &fact.Intent{Action: &operationcall.Action{ID: spec.Kind.String(), Target: spec.ID, Values: []byte(intent)}}
	}
	r.offline(func(repos *dependency.Repositories) error {
		_, err := repos.Operation.Starter.Start(r.t.Context(), spec)
		return err
	})
}

func (r *rebooted) leaveFolder(
	state folder.State,
) {
	r.t.Helper()
	made := owned.Spec{SpaceID: r.space, Key: "worktree", Path: filepath.Join(r.root, "worktree"), State: state, ForThread: refusedThread}
	r.offline(func(repos *dependency.Repositories) error {
		_, err := repos.Folder.Extension.Folders.Upsert(r.t.Context(), "git", made, 0)
		return err
	})
}

type stillClock struct{}

func (stillClock) Now() time.Time { return time.Now() }

func (stillClock) After(time.Duration) <-chan time.Time { return nil }

func TestRegression_Boot_StartsWithAThreadWhoseFolderIsNotReady(t *testing.T) {
	tests := map[string]folder.State{
		"its setup failed":             folder.Failed("the branch exists"),
		"its setup was still going on": folder.Busy(refusedThread),
		"its folder turns it away":     folder.Ready(),
	}
	for name, state := range tests {
		t.Run(name, func(t *testing.T) {
			r := homeWithOneThread(t)
			status, raw := r.create(r.space, map[string]any{"id": refusedThread, "provider": customAgent, "prompt": "hello"})
			require.Equal(t, http.StatusCreated, status, string(raw))
			require.Contains(t, string(raw), `"state":"failed"`)
			r.leaveFolder(state)

			r.boot()
			r.restart()

			assert.ElementsMatch(t, []string{keptThread, refusedThread}, r.threads())
		})
	}
}

func TestRegression_Boot_KeepsTheThreadsOfAnAgentThatIsGone(t *testing.T) {
	tests := map[string]func(r *rebooted){
		"removed": func(r *rebooted) {
			require.NoError(r.t, os.Remove(filepath.Join(r.home.Root(), "descriptors", customAgent+".yaml")))
		},
		"blocked": func(r *rebooted) { r.describe(customAgent, blockedDescriptor) },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			r := homeWithOneThread(t)
			status, raw := r.create(r.space, map[string]any{"id": refusedThread, "provider": customAgent, "prompt": "hello"})
			require.Equal(t, http.StatusCreated, status, string(raw))
			r.stop()
			change(r)

			r.boot()

			assert.ElementsMatch(t, []string{keptThread, refusedThread}, r.threads())
		})
	}
}
