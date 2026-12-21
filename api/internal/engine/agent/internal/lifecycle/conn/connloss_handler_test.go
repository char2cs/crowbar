package conn_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
)

func TestConnlossHandlerLost(t *testing.T) {
	conns := connfix.NewConns()
	connValue := connfix.NewConn(t)
	conns.Set("r1", connValue)
	conn.NewConnlossHandler(conns).Lost(context.Background(), connValue, "r1")
	require.Equal(t, model.AgentExitConnectionLost, connValue.LostReason())
	_, ok := conns.Get("r1")
	require.False(t, ok)
}

func TestConnlossHandlerLostIgnoresCanceled(t *testing.T) {
	conns := connfix.NewConns()
	connValue := connfix.NewConn(t)
	conns.Set("r1", connValue)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	conn.NewConnlossHandler(conns).Lost(ctx, connValue, "r1")
	require.Empty(t, connValue.LostReason())
	_, ok := conns.Get("r1")
	require.True(t, ok)
}
