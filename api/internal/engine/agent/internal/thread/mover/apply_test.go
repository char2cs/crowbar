package mover_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/internal/fixture/fake"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const (
	targetKey = "f2"
	targetDir = "/space/wt2"
	requestID = "req-1"
)

func requestMove(
	t *testing.T,
	w fixture.World,
	phase string,
) {
	t.Helper()
	order := 3
	w.Placement.Paths[targetKey] = targetDir
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: phase, RequestID: requestID, To: targetKey, ParentID: "parent", Order: &order, ToDir: targetDir,
	})
	require.NoError(t, err)
	_, _, err = w.Ledger.Append(t.Context(), fixture.ThreadID, row)
	require.NoError(t, err)
}

func TestThreadsApplyMove_PlacesTheThreadSetsItsCwdAndRecordsDone(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	requestMove(t, w, runner.MoveRequested)
	w.Placement.Placed = nil

	require.NoError(t, w.Threads.ApplyMove(t.Context(), fixture.ThreadID, requestID, "branch x"))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
	assert.Equal(t, []fake.Placed{{
		Space:     fixture.SpaceID,
		Thread:    fixture.ThreadID,
		Placement: folder.Placement{Folder: targetKey, ParentThread: domainthread.ID("parent"), Order: 3},
	}}, w.Placement.Placed)
	state, err := w.Ledger.State(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	assert.Equal(t, targetDir, state.MovedTo())
	assert.Contains(t, state.MoveNote(), "branch x")
	assert.Contains(t, state.MoveNote(), fixture.FolderDir)
}

func TestThreadsApplyMove_AFolderWithoutAPathGivesTheThreadTheSpaceRoot(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	requestMove(t, w, runner.MoveRequested)
	w.Placement.Paths[targetKey] = ""

	require.NoError(t, w.Threads.ApplyMove(t.Context(), fixture.ThreadID, requestID, ""))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, fake.RootDir, record.Cwd)
}

func TestThreadsApplyMove_ResumesAnApplyingMoveAfterACrash(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	requestMove(t, w, runner.MoveApplying)

	require.NoError(t, w.Threads.ApplyMove(t.Context(), fixture.ThreadID, requestID, ""))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
	state, err := w.Ledger.State(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}

func TestThreadsApplyMove_Refusals(t *testing.T) {
	tests := []struct {
		name    string
		request string
		target  folder.State
		prepare func(*testing.T, fixture.World)
		err     error
	}{
		{"no such pending request", "other", folder.Ready(), idle, modelrecord.ErrNoPendingMove},
		{"target failed", requestID, folder.Failed("boom"), idle, modelrecord.ErrMoveTargetFailed},
		{"target busy for a ready thread", requestID, folder.Busy("op"), startThread, modelrecord.ErrMoveTargetBusy},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := fixture.NewWorld(t)
			w.Pending(t, fixture.ThreadID)
			tc.prepare(t, w)
			requestMove(t, w, runner.MoveRequested)
			w.Placement.States[targetKey] = tc.target
			w.Placement.Placed = nil

			err := w.Threads.ApplyMove(t.Context(), fixture.ThreadID, tc.request, "")

			require.ErrorIs(t, err, tc.err)
			require.Empty(t, w.Placement.Placed)
			record, getErr := w.Threads.Get(t.Context(), fixture.ThreadID)
			require.NoError(t, getErr)
			assert.Equal(t, fixture.FolderDir, record.Cwd)
		})
	}
}

func idle(
	*testing.T,
	fixture.World,
) {
}

func startThread(
	t *testing.T,
	w fixture.World,
) {
	t.Helper()
	_, err := w.Threads.Start(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
}

func TestThreadsApplyMove_APendingThreadMovesIntoAStillBusyFolder(t *testing.T) {
	w := fixture.NewWorld(t)
	w.Pending(t, fixture.ThreadID)
	requestMove(t, w, runner.MoveRequested)
	w.Placement.States[targetKey] = folder.Busy("op")

	require.NoError(t, w.Threads.ApplyMove(t.Context(), fixture.ThreadID, requestID, ""))

	record, err := w.Threads.Get(t.Context(), fixture.ThreadID)
	require.NoError(t, err)
	assert.Equal(t, targetDir, record.Cwd)
}

func TestThreadsApplyMove_AMissingThread(t *testing.T) {
	w := fixture.NewWorld(t)

	err := w.Threads.ApplyMove(t.Context(), "missing", requestID, "")

	require.ErrorIs(t, err, modelrecord.ErrNotFound)
}
