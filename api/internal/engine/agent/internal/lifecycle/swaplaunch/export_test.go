package swaplaunch

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type FakeLedgerWatcher struct {
	Store   *FakeLedger
	OnWatch func()
	Err     error
}

func (w *FakeLedgerWatcher) Read(
	_ context.Context,
	_ string,
	_ int64,
	_ int,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

func (w *FakeLedgerWatcher) View(
	ctx context.Context,
	threadID string,
	fn func(ledger.State) error,
) error {
	st, err := w.Store.State(ctx, threadID)
	if err != nil {
		return err
	}
	return fn(st)
}

func (w *FakeLedgerWatcher) Watch(
	ctx context.Context,
	threadID string,
) (
	st ledger.State,
	changed <-chan struct{},
	err error,
) {
	if w.Err != nil {
		return ledger.State{}, nil, w.Err
	}
	if w.OnWatch != nil {
		w.OnWatch()
	}
	signal := make(chan struct{})
	close(signal)
	st, err = w.Store.State(ctx, threadID)
	return st, signal, err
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

func NewHold(
	t *testing.T,
) (
	lease.Hold,
	context.Context,
) {
	t.Helper()
	holds := lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks())
	hold, park, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	t.Cleanup(hold.Release)
	return hold, park
}

type FakeSwitchEnder struct {
	Live    table.Table[runlive.RunnerExit]
	Marked  []string
	Quit    []string
	QuitErr error
}

func (e *FakeSwitchEnder) MarkOutgoingEnding(
	threadID string,
) {
	e.Marked = append(e.Marked, threadID)
}

func (e *FakeSwitchEnder) QuitOutgoingCLI(
	_ context.Context,
	threadID string,
) error {
	e.Quit = append(e.Quit, threadID)
	if e.QuitErr == nil && e.Live.Admission != nil {
		e.Live.Remove("r1")
	}
	return e.QuitErr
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

type FakeProviders struct {
	RequireErr error
	Mcp        bool
	McpErr     error
}

func (p FakeProviders) RequireEnabled(
	_ context.Context,
	_ string,
) error {
	return p.RequireErr
}

func (p FakeProviders) MCPEnabled(
	_ context.Context,
	_ string,
) (
	bool,
	error,
) {
	return p.Mcp, p.McpErr
}

func StoreWith(
	t *testing.T,
	rows []ledger.Row,
) *FakeLedger {
	t.Helper()
	store := NewFakeLedger()
	if len(rows) == 0 {
		return store
	}
	_, _, err := store.Append(context.Background(), "t1", rows...)
	require.NoError(t, err)
	return store
}

func NewFakeLedger() *FakeLedger {
	return &FakeLedger{states: map[string]ledger.State{}}
}

func RunningTurnRows(
	t *testing.T,
	runnerID string,
) []ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", session.TurnStarted{RunnerID: runnerID})
	require.NoError(t, err)
	return []ledger.Row{row}
}

func RequireFailure(
	t *testing.T,
	err error,
	text string,
) {
	t.Helper()
	if text == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, text)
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
