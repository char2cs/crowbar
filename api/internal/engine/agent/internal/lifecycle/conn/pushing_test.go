package conn_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"

	"github.com/stretchr/testify/require"
)

func TestApiservePushWithoutConnection(t *testing.T) {
	_, ok, err := conn.NewPush(conn.NewConns()).Push(context.Background(), "r1", "s", "/w", "hi")
	require.NoError(t, err)
	require.False(t, ok)
}

func TestApiservePushDispatchFailure(t *testing.T) {
	conns := conn.NewConns()
	conns.Set("r1", conn.NewFailingConn(t))
	_, ok, err := conn.NewPush(conns).Push(context.Background(), "r1", "s", "/w", "hi")
	require.True(t, ok)
	require.Error(t, err)
}
