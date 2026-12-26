package move

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due/notice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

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

func MoveRow(
	t *testing.T,
	move runner.Move,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", move)
	require.NoError(t, err)
	return row
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) table.Table[runnerexit.Exit] {
	t.Helper()
	live := table.NewTable[runnerexit.Exit]()
	for _, member := range runners {
		require.NoError(t, live.Add(member))
	}
	return live
}

type FakeRecords struct {
	mu      sync.Mutex
	Records map[string]modelrecord.Record
	Applied []asynxModels.Command[modelrecord.Record]
	Err     error
}

func (r *FakeRecords) Get(
	_ context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.Records[id]
	if !ok {
		return modelrecord.Record{}, errors.New("no such thread")
	}
	return record, nil
}

func (r *FakeRecords) Apply(
	_ context.Context,
	command asynxModels.Command[modelrecord.Record],
) (
	modelrecord.Record,
	error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Applied = append(r.Applied, command)
	return modelrecord.Record{}, r.Err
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

func RunningTurnRows(
	t *testing.T,
	runnerID string,
) []ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", session.TurnStarted{RunnerID: runnerID})
	require.NoError(t, err)
	return []ledger.Row{row}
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

type DueRecorder struct {
	mu       sync.Mutex
	Spaces   []string
	Payloads []notice.Payload
	Err      error
}

func (r *DueRecorder) MoveDue(
	_ context.Context,
	spaceID string,
	payload notice.Payload,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Spaces = append(r.Spaces, spaceID)
	r.Payloads = append(r.Payloads, payload)
	return r.Err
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
