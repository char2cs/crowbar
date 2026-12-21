package halt

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/shutdown"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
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

func RunningTurnRows(
	t *testing.T,
	runnerID string,
) []ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", session.TurnStarted{RunnerID: runnerID})
	require.NoError(t, err)
	return []ledger.Row{row}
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

func NewEnd(
	store *FakeLedger,
	live table.Table[runlive.RunnerExit],
	ender *FakeStopEnder,
) StopEnd {
	moves := &FakeStopMoves{}
	plans := func(
		threadID string,
		runnerID string,
		kept string,
	) shutdown.StopPlanner {
		return plan.NewStopPlan(FakeStopTurns{}.LiveDiff, moves.CancelPending, threadID, runnerID, kept)
	}
	runner := shutdown.NewStopRunner(store, plans, ender.MarkEnding, presence.NewBackground())
	return NewStopEnd(
		exclusion.NewParks(), exclusion.NewLocks(), progress.NewPhases(FakeSnapshots{}), live,
		settle.NewStopStale(store, live).Settle, runner.Stop, ender.Retire,
	)
}

func NoInterrupts(
	_ context.Context,
	_ model.Runner,
) func(context.Context) {
	return nil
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

type FakeStopTurns struct{}

func (FakeStopTurns) LiveDiff(
	_ string,
	_ string,
) string {
	return "diff"
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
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
