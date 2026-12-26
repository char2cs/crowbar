package mover_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMoverFailMove_EndsThePendingMoveAndTheThreadStaysWhereItWas(t *testing.T) {
	w := newWorld(record.StatePending)
	requestMove(t, w, runner.MoveRequested)

	require.NoError(t, w.moving.FailMove(t.Context(), threadID, requestID, "prepare failed"))

	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	got, err := w.records.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, folderDir, got.Cwd)
	assert.Empty(t, state.MovedTo())
}

func TestMoverFailMove_NoSuchPendingMove(t *testing.T) {
	w := newWorld(record.StatePending)
	requestMove(t, w, runner.MoveRequested)

	err := w.moving.FailMove(t.Context(), threadID, "other", "x")

	require.ErrorIs(t, err, record.ErrNoPendingMove)
}
