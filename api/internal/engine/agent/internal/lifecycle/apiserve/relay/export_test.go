package relay

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

type FakeHooks struct{}

func (FakeHooks) Hook(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ []byte,
) (
	[]byte,
	string,
	error,
) {
	return nil, "", nil
}

type FakeAnswers struct{}

func (FakeAnswers) Await(
	_ context.Context,
	_ string,
) (
	[]byte,
	error,
) {
	return nil, nil
}

type FailingAgents struct{}

func (FailingAgents) HookAgent(
	_ context.Context,
	_ model.Runner,
) (
	port.HookAgent,
	error,
) {
	return port.HookAgent{}, errors.New("no agent")
}

func NewConn(
	t *testing.T,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	return NewConnServing(t, func(*peer.LinePeer) {})
}

func NewConnServing(
	t *testing.T,
	serve func(linePeer *peer.LinePeer),
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	d := ShippedDescriptor(t, "codex")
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

func ShippedDescriptor(
	t *testing.T,
	id string,
) *spawn.AliasDescriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}
