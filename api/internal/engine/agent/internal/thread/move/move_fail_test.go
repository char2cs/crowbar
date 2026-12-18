package move_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

func TestThreadsFailMove_EndsThePendingMoveAndTheThreadStaysWhereItWas(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	requestMove(t, w, ledger.MoveRequested)

	require.NoError(t, w.Threads.FailMove(t.Context(), fixture.ThreadID, requestID, "prepare failed"))

	state, err := w.Ledger.State(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, fixture.FolderDir, record.Cwd)
	assert.Empty(t, state.MovedTo())
}

func TestThreadsFailMove_NoSuchPendingMove(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	requestMove(t, w, ledger.MoveRequested)

	err := w.Threads.FailMove(t.Context(), fixture.ThreadID, "other", "x")

	require.ErrorIs(t, err, fault.ErrNoPendingMove)
}
