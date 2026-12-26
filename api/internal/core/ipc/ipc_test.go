package ipc_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/ipc"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestNewClient_BadHost_ReturnsError(t *testing.T) {
	t.Setenv(home.EnvVar, "relative/home")

	_, err := ipc.NewClient("unix://")

	require.ErrorContains(t, err, "must be an absolute path")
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
