package ipc_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/ipc"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestClient_PostJSON_OverUnixSocket(t *testing.T) {
	tmpDir := filepath.Join("/tmp", "cs.sock")
	sock := filepath.Join(tmpDir, "t.sock")
	defer func() { _ = os.RemoveAll(tmpDir) }()
	_ = os.MkdirAll(tmpDir, 0o755)
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", sock)
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()

	srv := &http.Server{Handler: http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		assert.Equal(t, "/v0/chats/c1/prompts", r.URL.Path)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"success":true}`))
	})}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()

	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)
	status, body, err := c.PostJSON(context.Background(), "/v0/chats/c1/prompts", map[string]string{"event": "session_start"})
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, status)
	require.Contains(t, string(body), "success")
	_ = os.Remove(sock)
}

func TestClient_PostJSON_OverTCP(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	srv := &http.Server{Handler: http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		assert.Equal(t, "/v0/chats/c1/prompts", r.URL.Path)
		_, _ = w.Write([]byte(`{"success":true}`))
	})}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	c, err := ipc.NewClient("tcp://" + ln.Addr().String())
	require.NoError(t, err)
	status, body, err := c.PostJSON(context.Background(), "/v0/chats/c1/prompts", map[string]string{"event": "x"})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, string(body), "success")
}

func TestClient_Get_OverUnixSocket(t *testing.T) {
	tmpDir := filepath.Join("/tmp", "cg.sock")
	sock := filepath.Join(tmpDir, "t.sock")
	defer func() { _ = os.RemoveAll(tmpDir) }()
	_ = os.MkdirAll(tmpDir, 0o755)
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", sock)
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()

	srv := &http.Server{Handler: http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v0/chats/c1/handoff", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"data":{"handoff":"X"}}`))
	})}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()

	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)
	status, body, err := c.Get(context.Background(), "/v0/chats/c1/handoff")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.Contains(t, string(body), "handoff")
	_ = os.Remove(sock)
}

func TestNewClient_BadHost_ReturnsError(t *testing.T) {
	t.Setenv(home.EnvVar, "relative/home")

	_, err := ipc.NewClient("unix://")

	require.ErrorContains(t, err, "must be an absolute path")
}

func TestClient_Get_DialFailure_ReturnsError(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "nope.sock")
	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)

	status, body, err := c.Get(context.Background(), "/v0/x")
	require.Error(t, err)
	require.Zero(t, status)
	require.Nil(t, body)
}

func TestClient_PostJSON_DialFailure_ReturnsError(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "nope.sock")
	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)

	status, body, err := c.PostJSON(context.Background(), "/v0/x", map[string]string{"a": "b"})
	require.Error(t, err)
	require.Zero(t, status)
	require.Nil(t, body)
}

func TestClient_Get_RequestCreationFailure_ReturnsError(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "unused.sock")
	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)

	_, _, err = c.Get(context.Background(), "/bad\npath")
	require.Error(t, err)
}

func TestClient_PostJSON_RequestCreationFailure_ReturnsError(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "unused.sock")
	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)

	_, _, err = c.PostJSON(context.Background(), "/bad\npath", map[string]string{"a": "b"})
	require.Error(t, err)
}

func TestClient_PostJSON_MarshalFailure_ReturnsError(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "unused.sock")
	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)

	_, _, err = c.PostJSON(context.Background(), "/v0/x", make(chan int))
	require.Error(t, err)
}

func TestClient_ATruncatedBodyIsReturned(t *testing.T) {
	sock := testutil.ShortSocket(t)
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "unix", sock)
	require.NoError(t, err)
	srv := &http.Server{Handler: http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.Header().Set("Content-Length", "100")
		if _, werr := w.Write([]byte(`{"su`)); werr != nil {
			t.Error(werr)
		}
	})}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	t.Cleanup(func() {
		require.NoError(t, srv.Close())
		require.ErrorIs(t, <-served, http.ErrServerClosed)
	})
	c, err := ipc.NewClient("unix://" + sock)
	require.NoError(t, err)

	_, _, err = c.Get(context.Background(), "/v0/x")
	require.Error(t, err)
	_, _, err = c.PostJSON(context.Background(), "/v0/x", map[string]string{"a": "b"})
	require.Error(t, err)
}

func TestClient_DefaultTimeoutStaysShortForInPTYCallbacks(t *testing.T) {
	require.Equal(t, 5*time.Second, ipc.DefaultTimeout)
}

func TestNewClientWithTimeout_GivesUpOnASlowServerAfterItsBudget(t *testing.T) {
	sock := testutil.ShortSocket(t)
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "unix", sock)
	require.NoError(t, err)
	release := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(
		_ http.ResponseWriter,
		_ *http.Request,
	) {
		<-release
	})}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	t.Cleanup(func() {
		close(release)
		require.NoError(t, srv.Close())
		require.ErrorIs(t, <-served, http.ErrServerClosed)
	})
	c, err := ipc.NewClientWithTimeout("unix://"+sock, 50*time.Millisecond)
	require.NoError(t, err)

	_, _, err = c.Get(context.Background(), "/v0/x")
	var netErr net.Error
	require.ErrorAs(t, err, &netErr)
	require.True(t, netErr.Timeout())
}
