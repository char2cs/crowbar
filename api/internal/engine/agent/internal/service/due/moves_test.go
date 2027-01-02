package due_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"
)

var _ structure.DueMoves = due.Moves(nil)

type heldLedger map[string]ledger.State

func (l heldLedger) Do(
	_ context.Context,
	chatID string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	state := l[chatID].Clone()
	rows, err := decide(state.Clone())
	if err != nil {
		return nil, state, err
	}
	for _, row := range rows {
		state.Apply(row)
	}
	l[chatID] = state
	return rows, state, nil
}

func (l heldLedger) State(
	_ context.Context,
	chatID string,
) (
	ledger.State,
	error,
) {
	return l[chatID].Clone(), nil
}

func (l heldLedger) requestPreparedMove(
	t *testing.T,
	chatID string,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: runner.MoveRequested, RequestID: "req-1", To: "f2", Prepare: "git.cut",
		PrepareValues: `{"a":1}`, Owner: "git",
	})
	require.NoError(t, err)
	_, _, err = l.Do(t.Context(), chatID, func(
		ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return []ledger.Row{row}, nil
	})
	require.NoError(t, err)
}

type twoThreads struct{}

func (twoThreads) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	if id != "t1" && id != "t2" {
		return record.Record{}, record.ErrNotFound
	}
	return record.Record{ID: id, SpaceID: "s1"}, nil
}

func (l heldLedger) OpenChats(
	context.Context,
) (
	open []string,
	err error,
) {
	for chatID, state := range l {
		if state.HasOpenWork() {
			open = append(open, chatID)
		}
	}
	slices.Sort(open)
	return open, nil
}

func newMoves() (
	moves due.Moves,
	held heldLedger,
) {
	held = heldLedger{}
	return due.New(due.Deps{Ledger: held, Sweep: held, Records: twoThreads{}}), held
}

type readLedger struct {
	heldLedger
	read *[]string
}

func (l readLedger) State(
	ctx context.Context,
	chatID string,
) (
	ledger.State,
	error,
) {
	*l.read = append(*l.read, chatID)
	return l.heldLedger.State(ctx, chatID)
}

func TestDueMovesWaiting_ReadsOnlyTheChatsWithOpenWork(t *testing.T) {
	held := heldLedger{"quiet": {}, "t1": {}, "gone": {}}
	held.requestPreparedMove(t, "t1")
	held.requestPreparedMove(t, "gone")
	read := &[]string{}
	moves := due.New(due.Deps{Ledger: readLedger{heldLedger: held, read: read}, Sweep: held, Records: twoThreads{}})
	require.NoError(t, moves.Park(t.Context(), "t1", "req-1", ""))
	require.NoError(t, moves.Park(t.Context(), "gone", "req-1", ""))

	waiting, err := moves.Waiting(t.Context(), "s1", "f2")
	elsewhere, elsewhereErr := moves.Waiting(t.Context(), "s2", "f2")

	require.NoError(t, err)
	require.NoError(t, elsewhereErr)
	require.Len(t, waiting, 1)
	assert.Equal(t, "t1", waiting[0].Thread)
	assert.Empty(t, elsewhere)
	assert.NotContains(t, *read, "quiet")
}

type findCase struct {
	name     string
	request  string
	wantOpen bool
}

func (c findCase) run(
	t *testing.T,
) {
	t.Helper()
	moves, held := newMoves()
	held.requestPreparedMove(t, "t1")

	move, open, err := moves.Find(t.Context(), "t1", c.request)

	require.NoError(t, err)
	assert.Equal(t, c.wantOpen, open)
	if !c.wantOpen {
		return
	}
	assert.Equal(t, extension.DueMove{
		Thread: "t1", RequestID: "req-1", Target: "f2", Owner: "git",
		Origin: event.UserOrigin(), Values: `{"a":1}`,
	}, move)
}

func TestDueMovesFind(t *testing.T) {
	tests := []findCase{
		{"an open move", "req-1", true},
		{"another request is not open", "other", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestDueMovesPark_KeepsThePreparedNoteUntilTheFolderIsReady(t *testing.T) {
	moves, held := newMoves()
	held.requestPreparedMove(t, "t1")
	held.requestPreparedMove(t, "t2")

	before, beforeErr := moves.Waiting(t.Context(), "s1", "f2")
	require.NoError(t, beforeErr)
	require.NoError(t, moves.Park(t.Context(), "t1", "req-1", "kept"))
	require.NoError(t, moves.Park(t.Context(), "t1", "req-1", "again"))
	require.NoError(t, moves.Park(t.Context(), "t2", "other", "ignored"))
	parked, open, findErr := moves.Find(t.Context(), "t1", "req-1")
	waiting, waitErr := moves.Waiting(t.Context(), "s1", "f2")
	elsewhere, elsewhereErr := moves.Waiting(t.Context(), "s1", "f9")

	require.NoError(t, findErr)
	require.NoError(t, waitErr)
	require.NoError(t, elsewhereErr)
	assert.Len(t, before, 2)
	assert.True(t, open)
	assert.True(t, parked.Parked)
	assert.Equal(t, "kept", parked.Note)
	require.Len(t, waiting, 2)
	assert.Equal(t, parked, waiting[0])
	assert.False(t, waiting[1].Parked)
	assert.Empty(t, elsewhere)
}
