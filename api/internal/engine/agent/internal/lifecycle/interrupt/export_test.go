package interrupt

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/shutdown"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) table.Table[runlive.RunnerExit] {
	t.Helper()
	live := table.NewTable[runlive.RunnerExit]()
	for _, runner := range runners {
		require.NoError(t, live.Add(runner))
	}
	return live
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

type FakeStopEnder struct {
	mu        sync.Mutex
	Marked    []string
	Retired   []string
	MarkOK    bool
	RetireErr error
}

func (e *FakeStopEnder) MarkEnding(
	runner model.Runner,
	cause string,
) (
	<-chan struct{},
	bool,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Marked = append(e.Marked, runner.ID+"/"+cause)
	return nil, e.MarkOK
}

func (e *FakeStopEnder) Retire(
	_ context.Context,
	runner model.Runner,
	cause string,
) (
	<-chan struct{},
	error,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Retired = append(e.Retired, runner.ID+"/"+cause)
	return nil, e.RetireErr
}

func NewStopEnd(
	store *FakeLedger,
	live table.Table[runlive.RunnerExit],
	ender *FakeStopEnder,
) halt.StopEnd {
	moves := &FakeStopMoves{}
	plans := func(
		threadID string,
		runnerID string,
		kept string,
	) shutdown.StopPlanner {
		return plan.NewStopPlan(FakeStopTurns{}.LiveDiff, moves.CancelPending, threadID, runnerID, kept)
	}
	runner := shutdown.NewStopRunner(store, plans, ender.MarkEnding, presence.NewBackground())
	return halt.NewStopEnd(
		exclusion.NewParks(), exclusion.NewLocks(), progress.NewPhases(FakeSnapshots{}), live,
		settle.NewStopStale(store, live).Settle, runner.Stop, ender.Retire,
	)
}

type FakeStopTurns struct{}

func (FakeStopTurns) LiveDiff(
	_ string,
	_ string,
) string {
	return "diff"
}

type FakeStopMoves struct {
	Err     error
	Reasons []string
}

func (m *FakeStopMoves) CancelPending(
	_ ledger.State,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	m.Reasons = append(m.Reasons, reason)
	return nil, m.Err
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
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

type FakeCalls struct {
	Wire    string
	Payload map[string]string
	Ok      bool
	Kinds   []string
	Values  []map[string]string
}

func (c *FakeCalls) OutboundCall(
	_ *spawn.AliasDescriptor,
	kind string,
	values map[string]string,
) (
	string,
	map[string]string,
	bool,
) {
	c.Kinds = append(c.Kinds, kind)
	c.Values = append(c.Values, values)
	return c.Wire, c.Payload, c.Ok
}

type FakeCapabilityDescriptors struct {
	D   *spawn.AliasDescriptor
	Err error
}

func (d FakeCapabilityDescriptors) Get(
	_ context.Context,
	_ string,
) (
	*spawn.AliasDescriptor,
	error,
) {
	return d.D, d.Err
}
