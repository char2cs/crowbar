package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

func TestThreadsFailMove_EndsThePendingMoveAndTheThreadStaysWhereItWas(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.requestMove(t, ledger.MoveRequested)

	require.NoError(t, w.threads.FailMove(t.Context(), threadID, requestID, "prepare failed"))

	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, folderDir, record.Cwd)
	assert.Empty(t, state.MovedTo())
}

func TestThreadsFailMove_NoSuchPendingMove(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.requestMove(t, ledger.MoveRequested)

	err := w.threads.FailMove(t.Context(), threadID, "other", "x")

	require.ErrorIs(t, err, thread.ErrNoPendingMove)
}
