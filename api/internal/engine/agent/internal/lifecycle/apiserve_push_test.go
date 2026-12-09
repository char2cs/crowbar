package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestApiservePushWithoutConnection(t *testing.T) {
	_, ok, err := lifecycle.NewApiservePush(newConns()).Push(context.Background(), "r1", "s", "/w", "hi")
	require.NoError(t, err)
	require.False(t, ok)
}

func TestApiservePushDispatchFailure(t *testing.T) {
	conns := newConns()
	conns.Set("r1", newFailingConn(t))
	_, ok, err := lifecycle.NewApiservePush(conns).Push(context.Background(), "r1", "s", "/w", "hi")
	require.True(t, ok)
	require.Error(t, err)
}
