package internal_test

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/tlsid"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestRun_CancelledContext_Returns(t *testing.T) {
	c, err := internal.New(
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

func TestRun_ServesOnlyTheRunnerHookRouteOnALoopbackPort(t *testing.T) {
	home := t.TempDir()
	c, err := internal.New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(home))
	require.NoError(t, err)
	t.Cleanup(c.Close)
	url, err := hookurl.Read(home)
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
	c, err := internal.New(context.Background(), "unix://"+sock, nil, option.WithHomeDir(h.Root()))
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

func TestRegression_DeviceAccess_SurvivesARestart(t *testing.T) {
	h := testutil.FixtureHome(t)
	port := freePort(t)
	boot := func() (
		*device,
		func(),
	) {
		sock := testutil.ShortSocket(t)
		c, err := internal.New(context.Background(), "unix://"+sock, nil, option.WithHomeDir(h.Root()))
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

	c := internal.NewServing(t, &http.Server{Handler: http.NewServeMux()}, ln)

	done := make(chan error, 1)
	go func() { done <- c.Run(context.Background()) }()

	require.Error(t, <-done, "Run must surface the Serve failure instead of swallowing it")
}

func TestWarnHaltedBoot_WarnsOnlyOfFailuresBesidesTheHalt(t *testing.T) {
	halt := &migrate.Halt{Reason: migrate.HaltStepFailed, Message: "step 1 of 5 failed"}
	closeFailure := errors.New("injected close failure")
	warnings := testutil.CaptureLog(t, testutil.AtLeast(slog.LevelWarn))

	internal.WarnHaltedBoot(errors.Join(fmt.Errorf("internal: app: %w", errors.Join(fmt.Errorf("app: migrate: %w", halt)))))
	require.Empty(t, warnings, "the halt alone")
	internal.WarnHaltedBoot(errors.Join(fmt.Errorf("internal: app: %w", halt), closeFailure))

	require.Len(t, warnings, 1)
	logged, ok := testutil.Attrs(<-warnings)["err"].Any().(error)
	require.True(t, ok, "the warning carries the boot's error")
	require.ErrorIs(t, logged, closeFailure)
	require.ErrorIs(t, logged, halt)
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

	c := internal.NewServing(t, &http.Server{Handler: http.HandlerFunc(respondOK)}, unixLn, tcpLn)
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
	c := internal.NewServing(t, internal.NewHTTPServer(http.HandlerFunc(echoOrOK), 50*time.Millisecond), tcpLn)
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
