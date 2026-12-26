package repair

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

func MoveRow(
	t *testing.T,
	move runner.Move,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", move)
	require.NoError(t, err)
	return row
}

type FakeMoveApplier struct {
	ApplyErr error
	Applied  []string
	Notes    []string
	Failed   []string
}

func (a *FakeMoveApplier) ApplyMove(
	_ context.Context,
	id string,
	requestID string,
	note string,
) error {
	a.Applied = append(a.Applied, id+"/"+requestID)
	a.Notes = append(a.Notes, note)
	return a.ApplyErr
}

func (a *FakeMoveApplier) FailMove(
	_ context.Context,
	id string,
	requestID string,
	reason string,
) error {
	a.Failed = append(a.Failed, id+"/"+requestID+"/"+reason)
	return nil
}

type FakeSweep struct {
	Open       []string
	Compacting []string
	Err        error
}

func (s FakeSweep) OpenChats(
	_ context.Context,
) (
	[]string,
	error,
) {
	return s.Open, s.Err
}

func (FakeSweep) Release(
	string,
) {
}

func (s FakeSweep) CompactingChats(
	_ context.Context,
) (
	[]string,
	error,
) {
	return s.Compacting, s.Err
}

func (s FakeSweep) Forget(
	_ context.Context,
	_ string,
) error {
	return nil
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
