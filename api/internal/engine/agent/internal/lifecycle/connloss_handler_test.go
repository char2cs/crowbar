package lifecycle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadconn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/conn"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func newConns() *lifecycle.RunnerConns {
	return threadconn.NewConns[*protocol.APIConn, *spawn.AliasDescriptor]()
}

func newConn(
	t *testing.T,
) *lifecycle.RunnerConn {
	t.Helper()
	return newConnServing(t, func(*testutil.LinePeer) {})
}

func newConnServing(
	t *testing.T,
	serve func(peer *testutil.LinePeer),
) *lifecycle.RunnerConn {
	t.Helper()
	d := shippedDescriptor(t, "codex")
	in, out, peer := testutil.StdioPipe(t)
	go func() {
		serveHandshake(peer)
		serve(peer)
	}()
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	return threadconn.NewConn[*protocol.APIConn, *spawn.AliasDescriptor](driver, func() {}, func() {})
}

func serveHandshake(
	peer *testutil.LinePeer,
) {
	var hello struct {
		ID any `json:"id"`
	}
	if peer.ReadJSON(&hello) != nil {
		return
	}
	if peer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	_, _ = peer.Read()
}

func TestConnlossHandlerLost(t *testing.T) {
	conns := newConns()
	conn := newConn(t)
	conns.Set("r1", conn)
	lifecycle.NewConnlossHandler(conns).Lost(context.Background(), conn, "r1")
	require.Equal(t, exit.ConnectionLost, conn.LostReason())
	_, ok := conns.Get("r1")
	require.False(t, ok)
}

func TestConnlossHandlerLostIgnoresCanceled(t *testing.T) {
	conns := newConns()
	conn := newConn(t)
	conns.Set("r1", conn)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	lifecycle.NewConnlossHandler(conns).Lost(ctx, conn, "r1")
	require.Empty(t, conn.LostReason())
	_, ok := conns.Get("r1")
	require.True(t, ok)
}

func newFailingConn(
	t *testing.T,
) *lifecycle.RunnerConn {
	t.Helper()
	d := shippedDescriptor(t, "codex")
	in, out, peer := testutil.StdioPipe(t)
	go func() {
		serveHandshake(peer)
		_ = peer.Close()
	}()
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	return threadconn.NewConn[*protocol.APIConn, *spawn.AliasDescriptor](driver, func() {}, func() {})
}
