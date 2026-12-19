package thread_test

import (
	"testing"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

const (
	targetKey = "f2"
	targetDir = "/space/wt2"
	requestID = "req-1"
)

func (w world) requestMove(
	t *testing.T,
	phase string,
) {
	t.Helper()
	order := 3
	w.placement.paths[targetKey] = targetDir
	row, err := ledger.NewRow(ledger.KindMove, "", "", ledger.Move{
		Phase: phase, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
}

func TestThreadsApplyMove_PlacesTheThreadSetsItsCwdAndRecordsDone(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.requestMove(t, ledger.MoveRequested)
	w.placement.placed = nil

	require.NoError(t, w.threads.ApplyMove(t.Context(), threadID, requestID, "branch x"))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
	assert.Equal(t, []placed{{
		space:     spaceID,
		thread:    threadID,
		placement: folder.Placement{Folder: targetKey, ParentThread: domainthread.ID("parent"), Order: 3},
	}}, w.placement.placed)
	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	assert.Equal(t, targetDir, state.MovedTo())
	assert.Contains(t, state.MoveNote(), "branch x")
	assert.Contains(t, state.MoveNote(), folderDir)
}

func TestThreadsApplyMove_AFolderWithoutAPathGivesTheThreadTheSpaceRoot(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.requestMove(t, ledger.MoveRequested)
	w.placement.paths[targetKey] = ""

	require.NoError(t, w.threads.ApplyMove(t.Context(), threadID, requestID, ""))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, rootDir, record.Cwd)
}

func TestThreadsApplyMove_ResumesAnApplyingMoveAfterACrash(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.requestMove(t, ledger.MoveApplying)

	require.NoError(t, w.threads.ApplyMove(t.Context(), threadID, requestID, ""))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsApplyMove_Refusals(t *testing.T) {
	tests := []struct {
		name    string
		request string
		target  folder.State
		prepare func(world, *testing.T)
		err     error
	}{
		{"no such pending request", "other", folder.Ready(), world.idle, thread.ErrNoPendingMove},
		{"target failed", requestID, folder.Failed("boom"), world.idle, thread.ErrMoveTargetFailed},
		{"target busy for a ready thread", requestID, folder.Busy("op"), world.start, thread.ErrMoveTargetBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.pending(t, threadID)
			tc.prepare(w, t)
			w.requestMove(t, ledger.MoveRequested)
			w.placement.states[targetKey] = tc.target
			w.placement.placed = nil

			err := w.threads.ApplyMove(t.Context(), threadID, tc.request, "")

			require.ErrorIs(t, err, tc.err)
			require.Empty(t, w.placement.placed)
			record, getErr := w.threads.Get(t.Context(), threadID)
			require.NoError(t, getErr)
			assert.Equal(t, folderDir, record.Cwd)
		})
	}
}

func (w world) idle(
	*testing.T,
) {
}

func (w world) start(
	t *testing.T,
) {
	t.Helper()
	_, err := w.threads.Start(t.Context(), threadID)
	require.NoError(t, err)
}

func TestThreadsApplyMove_APendingThreadMovesIntoAStillBusyFolder(t *testing.T) {
	w := newWorld(t)
	w.pending(t, threadID)
	w.requestMove(t, ledger.MoveRequested)
	w.placement.states[targetKey] = folder.Busy("op")

	require.NoError(t, w.threads.ApplyMove(t.Context(), threadID, requestID, ""))

	record, err := w.threads.Get(t.Context(), threadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
}

func TestThreadsApplyMove_AMissingThread(t *testing.T) {
	w := newWorld(t)

	err := w.threads.ApplyMove(t.Context(), "missing", requestID, "")

	require.ErrorIs(t, err, thread.ErrNotFound)
}
