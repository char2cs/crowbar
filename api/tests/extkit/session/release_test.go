package session_test

import (
	"context"
	"net"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func TestAwaitReleased(t *testing.T) {
	t.Run("a socket nobody listens on is released", func(t *testing.T) {
		missing := filepath.Join(crowbar.ShortDir(t), "none.sock")

		require.NoError(t, session.AwaitReleased(t.Context(), missing))
	})
	t.Run("a listener that closes releases the waiter", func(t *testing.T) {
		socket := filepath.Join(crowbar.ShortDir(t), "held.sock")
		listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
		require.NoError(t, err)
		released := make(chan error, 1)
		go func() { released <- session.AwaitReleased(t.Context(), socket) }()

		require.NoError(t, listener.Close())

		require.NoError(t, <-released)
	})
	t.Run("a listener that stays open outlasts the context", func(t *testing.T) {
		socket := filepath.Join(crowbar.ShortDir(t), "alive.sock")
		listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, listener.Close()) })
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		require.ErrorIs(t, session.AwaitReleased(ctx, socket), context.Canceled)
	})
}
