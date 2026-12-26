package conn_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/conn"
)

func TestApiserveWatchExitMissingConnection(t *testing.T) {
	conns := conn.NewConns()
	require.False(t, conn.NewApiserveWatch(conns).Exit("r1", func(string) {}))
}

func TestApiserveWatchExitReportsLoss(t *testing.T) {
	conns := conn.NewConns()
	connValue := conn.NewConn(t)
	conns.Set("r1", connValue)
	lost := make(chan string, 1)
	require.True(t, conn.NewApiserveWatch(conns).Exit("r1", func(reason string) { lost <- reason }))
	connValue.Lose("connection-lost")
	conns.Drop("r1")
	require.Equal(t, "connection-lost", <-lost)
}

func TestApiserveWatchExitSkipsDetached(t *testing.T) {
	conns := conn.NewConns()
	connValue := conn.NewConn(t)
	conns.Set("r1", connValue)
	lost := make(chan string, 1)
	require.True(t, conn.NewApiserveWatch(conns).Exit("r1", func(reason string) { lost <- reason }))
	connValue.Detach()
	conns.Drop("r1")
	<-connValue.Gone()
	require.Empty(t, lost)
}
