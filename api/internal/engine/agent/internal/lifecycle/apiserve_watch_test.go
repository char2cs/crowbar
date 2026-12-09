package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestApiserveWatchExitMissingConnection(t *testing.T) {
	conns := newConns()
	require.False(t, lifecycle.NewApiserveWatch(conns).Exit("r1", func(string) {}))
}

func TestApiserveWatchExitReportsLoss(t *testing.T) {
	conns := newConns()
	conn := newConn(t)
	conns.Set("r1", conn)
	lost := make(chan string, 1)
	require.True(t, lifecycle.NewApiserveWatch(conns).Exit("r1", func(reason string) { lost <- reason }))
	conn.Lose("connection-lost")
	conns.Drop("r1")
	require.Equal(t, "connection-lost", <-lost)
}

func TestApiserveWatchExitSkipsDetached(t *testing.T) {
	conns := newConns()
	conn := newConn(t)
	conns.Set("r1", conn)
	lost := make(chan string, 1)
	require.True(t, lifecycle.NewApiserveWatch(conns).Exit("r1", func(reason string) { lost <- reason }))
	conn.Detach()
	conns.Drop("r1")
	<-conn.Gone()
	require.Empty(t, lost)
}
