package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var _ structure.DueMoves = (*agent.DueMoves)(nil)

func (w world) requestPreparedMove(
	t *testing.T,
	id string,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, Prepare: "git.cut",
		PrepareValues: `{"a":1}`, Owner: "git",
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), id, row)
	require.NoError(t, err)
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
	w := newWorld(t)
	w.create(t, "t1")
	w.requestPreparedMove(t, "t1")

	move, open, err := w.agent.DueMoves().Find(t.Context(), "t1", c.request)

	require.NoError(t, err)
	assert.Equal(t, c.wantOpen, open)
	if !c.wantOpen {
		return
	}
	assert.Equal(t, extension.DueMove{
		Thread: "t1", RequestID: requestID, Target: targetKey, Owner: "git",
		Origin: origin.UserOrigin(), Values: `{"a":1}`,
	}, move)
}

func TestDueMovesFind(t *testing.T) {
	tests := []findCase{
		{"an open move", requestID, true},
		{"another request is not open", "other", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestDueMovesPark_KeepsThePreparedNoteUntilTheFolderIsReady(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.create(t, "t2")
	w.requestPreparedMove(t, "t1")
	w.requestPreparedMove(t, "t2")
	moves := w.agent.DueMoves()

	before, beforeErr := moves.Waiting(t.Context(), spaceID, targetKey)
	require.NoError(t, beforeErr)
	require.NoError(t, moves.Park(t.Context(), "t1", requestID, "kept"))
	require.NoError(t, moves.Park(t.Context(), "t1", requestID, "again"))
	require.NoError(t, moves.Park(t.Context(), "t2", "other", "ignored"))
	parked, open, findErr := moves.Find(t.Context(), "t1", requestID)
	waiting, waitErr := moves.Waiting(t.Context(), spaceID, targetKey)
	elsewhere, elsewhereErr := moves.Waiting(t.Context(), spaceID, "f9")

	require.NoError(t, findErr)
	require.NoError(t, waitErr)
	require.NoError(t, elsewhereErr)
	assert.Empty(t, before)
	assert.True(t, open)
	assert.True(t, parked.Parked)
	assert.Equal(t, "kept", parked.Note)
	assert.Equal(t, []extension.DueMove{parked}, waiting)
	assert.Empty(t, elsewhere)
}

func TestDueMovesPark_AppliesWithTheNoteOnceTheFolderIsReady(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	w.requestPreparedMove(t, "t1")
	require.NoError(t, w.agent.DueMoves().Park(t.Context(), "t1", requestID, "kept"))

	require.NoError(t, w.agent.Threads().ApplyMove(t.Context(), "t1", requestID, "kept"))

	state, err := w.ledger.State(t.Context(), "t1")
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	assert.Contains(t, state.MoveNote(), "kept")
}
