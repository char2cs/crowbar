package startup

import (
	"context"
	"os/exec"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func ShippedDescriptor(
	t *testing.T,
	id string,
) *spawn.AliasDescriptor {
	t.Helper()
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

type FakeOrigins struct{}

func (FakeOrigins) Origin(
	_ string,
	_ string,
	_ string,
) protocol.ApidriverOrigin {
	return nil
}

type FakePlan struct{}

func (FakePlan) Steps(
	_ *spawn.AliasDescriptor,
	_ modelselection.Selection,
) []spawn.Step {
	return nil
}

func (FakePlan) APISteps(
	_ *spawn.AliasDescriptor,
	_ modelselection.Selection,
) []spawn.Step {
	return nil
}

func (FakePlan) Resolve(
	_ *spawn.AliasDescriptor,
	selection modelselection.Selection,
) modelselection.Selection {
	return selection
}

type FakeBinPath struct{}

func (FakeBinPath) Resolve(
	name string,
) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return name
	}
	return path
}

func NewFakeLedger() *FakeLedger {
	return &FakeLedger{states: map[string]ledger.State{}}
}

type FakeLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	Rows   []ledger.Row
	seq    int64
}

func (l *FakeLedger) Do(
	_ context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.states[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *FakeLedger) Append(
	_ context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *FakeLedger) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.states[id].Clone(), nil
}

func (l *FakeLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
		l.Rows = append(l.Rows, row)
	}
	l.states[id] = state
	return state
}

func (l *FakeLedger) Kinds() (
	kinds []ledger.Kind,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, row := range l.Rows {
		kinds = append(kinds, row.Kind)
	}
	return kinds
}

func NewFailingConn(
	t *testing.T,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	d := ShippedDescriptor(t, "codex")
	in, out, linePeer := peer.StdioPipe(t)
	go func() {
		serveHandshake(linePeer)
		_ = linePeer.Close()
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

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}

func ForkWith(
	bin env.BinPath,
) func(argv, env []string) (func(), protocol.JSONRPCStdio, error) {
	return func(
		argv []string,
		environ []string,
	) (
		func(),
		protocol.JSONRPCStdio,
		error,
	) {
		return apiproc.ForkApiserve(bin, argv, environ)
	}
}
