package conn_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
)

func TestLossHandlerLost(t *testing.T) {
	conns := conn.NewConns()
	connValue := conn.NewConn(t)
	conns.Set("r1", connValue)
	conn.NewLossHandler(conns).Lost(context.Background(), connValue, "r1")
	require.Equal(t, model.AgentExitConnectionLost, connValue.LostReason())
	_, ok := conns.Get("r1")
	require.False(t, ok)
}

func TestLossHandlerLostIgnoresCanceled(t *testing.T) {
	conns := conn.NewConns()
	connValue := conn.NewConn(t)
	conns.Set("r1", connValue)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	conn.NewLossHandler(conns).Lost(ctx, connValue, "r1")
	require.Empty(t, connValue.LostReason())
	_, ok := conns.Get("r1")
	require.True(t, ok)
}
