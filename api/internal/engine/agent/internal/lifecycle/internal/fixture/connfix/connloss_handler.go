package connfix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/surfacefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func NewConns() live.RunnerConns {
	return registry.NewConns[*live.RunnerConn]()
}

func NewConn(
	t *testing.T,
) *live.RunnerConn {
	t.Helper()
	return NewConnServing(t, func(*peer.LinePeer) {})
}

func NewConnServing(
	t *testing.T,
	serve func(linePeer *peer.LinePeer),
) *live.RunnerConn {
	t.Helper()
	d := surfacefix.ShippedDescriptor(t, "codex")
	in, out, linePeer := peer.StdioPipe(t)
	go func() {
		serveHandshake(linePeer)
		serve(linePeer)
	}()
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	return link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, func() {}, func() {})
}

func serveHandshake(
	linePeer *peer.LinePeer,
) {
	var hello struct {
		ID any `json:"id"`
	}
	if linePeer.ReadJSON(&hello) != nil {
		return
	}
	if linePeer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	_, _ = linePeer.Read()
}

func NewFailingConn(
	t *testing.T,
) *live.RunnerConn {
	t.Helper()
	d := surfacefix.ShippedDescriptor(t, "codex")
	in, out, linePeer := peer.StdioPipe(t)
	go func() {
		serveHandshake(linePeer)
		_ = linePeer.Close()
	}()
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	return link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, func() {}, func() {})
}
