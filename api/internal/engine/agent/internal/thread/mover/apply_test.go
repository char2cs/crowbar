package mover_test

import (
	"context"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/mover"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	spaceID   = "s1"
	threadID  = "t1"
	folderDir = "/space/wt"
	rootDir   = "/space"
	targetKey = "f2"
	targetDir = "/space/wt2"
	requestID = "req-1"
)

type memory struct {
	rows map[string]record.Record
}

func (m *memory) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	row, ok := m.rows[id]
	if !ok {
		return record.Record{}, record.ErrNotFound
	}
	return row, nil
}

func (m *memory) Apply(
	_ context.Context,
	c asynxModels.Command[record.Record],
) (
	record.Record,
	error,
) {
	var current *record.Record
	if row, ok := m.rows[c.AggregateID()]; ok {
		current = &row
	}
	if err := c.Validate(current); err != nil {
		return record.Record{}, err
	}
	next := c.EmitEvent(current)
	m.rows[c.AggregateID()] = next
	return next, nil
}

type fakeLedger struct {
	mu     sync.Mutex
	states map[string]ledger.State
	seq    int64
}

func (l *fakeLedger) Do(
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

func (l *fakeLedger) Append(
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

func (l *fakeLedger) State(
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

func (l *fakeLedger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.states[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.states[id] = state
	return state
}

type placed struct {
	Space     string
	Thread    domainthread.ID
	Placement folder.Placement
}

type placement struct {
	paths  map[string]string
	states map[string]folder.State
	placed []placed
}

func (p *placement) Place(
	_ context.Context,
	space string,
	id domainthread.ID,
	at folder.Placement,
) error {
	p.placed = append(p.placed, placed{Space: space, Thread: id, Placement: at})
	return nil
}

func (p *placement) Path(
	_ context.Context,
	folderID string,
) (
	string,
	error,
) {
	return p.paths[folderID], nil
}

func (p *placement) State(
	_ context.Context,
	folderID string,
) (
	folder.State,
	error,
) {
	if state, ok := p.states[folderID]; ok {
		return state, nil
	}
	return folder.Ready(), nil
}

type world struct {
	records   *memory
	ledger    *fakeLedger
	placement *placement
	moving    *mover.Mover
}

func newWorld(
	state string,
) *world {
	w := &world{
		records:   &memory{rows: map[string]record.Record{threadID: {ID: threadID, SpaceID: spaceID, Cwd: folderDir, State: state}}},
		ledger:    &fakeLedger{states: map[string]ledger.State{}},
		placement: &placement{paths: map[string]string{targetKey: targetDir}, states: map[string]folder.State{}},
	}
	w.moving = mover.New(mover.Deps{
		Ledger:    w.ledger,
		Placement: w.placement,
		Records:   w.records,
		SpaceRoot: func(context.Context, string) (string, error) { return rootDir, nil },
	})
	return w
}

func requestMove(
	t *testing.T,
	w *world,
	phase string,
) {
	t.Helper()
	order := 3
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: phase, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func TestMoverApplyMove_PlacesTheThreadSetsItsCwdAndRecordsDone(t *testing.T) {
	w := newWorld(record.StatePending)
	requestMove(t, w, runner.MoveRequested)

	require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, "branch x"))

	got, err := w.records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, got.Cwd)
	assert.Equal(t, []placed{{
		Space:     spaceID,
		Thread:    threadID,
		Placement: folder.Placement{Folder: targetKey, ParentThread: domainthread.ID("parent"), Order: 3},
	}}, w.placement.placed)
	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	assert.Equal(t, targetDir, state.MovedTo())
	assert.Contains(t, state.MoveNote(), "branch x")
	assert.Contains(t, state.MoveNote(), folderDir)
}

func TestMoverApplyMove_AFolderWithoutAPathGivesTheThreadTheSpaceRoot(t *testing.T) {
	w := newWorld(record.StatePending)
	requestMove(t, w, runner.MoveRequested)
	w.placement.paths[targetKey] = ""

	require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

	got, err := w.records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, rootDir, got.Cwd)
}

func TestMoverApplyMove_ResumesAnApplyingMoveAfterACrash(t *testing.T) {
	w := newWorld(record.StatePending)
	requestMove(t, w, runner.MoveApplying)

	require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

	got, err := w.records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, got.Cwd)
	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestMoverApplyMove_Refusals(t *testing.T) {
	tests := []struct {
		name    string
		request string
		target  folder.State
		thread  string
		err     error
	}{
		{"no such pending request", "other", folder.Ready(), record.StatePending, record.ErrNoPendingMove},
		{"target failed", requestID, folder.Failed("boom"), record.StatePending, record.ErrMoveTargetFailed},
		{"target busy for a ready thread", requestID, folder.Busy("op"), record.StateReady, record.ErrMoveTargetBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(tc.thread)
			requestMove(t, w, runner.MoveRequested)
			w.placement.states[targetKey] = tc.target

			err := w.moving.ApplyMove(t.Context(), threadID, tc.request, "")

			require.ErrorIs(t, err, tc.err)
			require.Empty(t, w.placement.placed)
			got, getErr := w.records.Get(t.Context(), threadID)
			require.NoError(t, getErr)
			assert.Equal(t, folderDir, got.Cwd)
		})
	}
}

func TestMoverApplyMove_APendingThreadMovesIntoAStillBusyFolder(t *testing.T) {
	w := newWorld(record.StatePending)
	requestMove(t, w, runner.MoveRequested)
	w.placement.states[targetKey] = folder.Busy("op")

	require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

	got, err := w.records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, got.Cwd)
}

func TestMoverApplyMove_AMissingThread(t *testing.T) {
	err := newWorld(record.StatePending).moving.ApplyMove(t.Context(), "missing", requestID, "")

	require.ErrorIs(t, err, record.ErrNotFound)
}
