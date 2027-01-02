package mover_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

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

func TestMoverApplyMove_AMoveWithoutAnOrderAsksForNoPosition(t *testing.T) {
	w := newWorld(record.StatePending)
	requestUnorderedMove(t, w)

	require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

	require.Len(t, w.placement.placed, 1)
	assert.Equal(t, folder.NoPosition, w.placement.placed[0].Placement.Order)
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

func TestMoverApplyMove_AUsersOwnMovePutsTheThreadExactlyThere(t *testing.T) {
	w := newWorld(record.StatePending)
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{
		Phase: runner.MoveRequested, RequestID: requestID, To: targetKey, By: event.OriginKindUser, Following: []string{"t2"},
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)

	require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

	assert.Empty(t, w.placement.placed)
	require.Len(t, w.placement.put, 1)
	assert.Equal(t, folder.Placement{Folder: targetKey, Order: folder.NoPosition}, w.placement.put[0].Placement)
	assert.Equal(t, []string{"t2"}, w.placement.put[0].Following)
}

func TestMoverApplyMove_AMoveToTheSpaceRootGivesTheThreadTheSpaceRoot(t *testing.T) {
	for _, phase := range []string{runner.MoveRequested, runner.MoveApplying} {
		t.Run(phase, func(t *testing.T) {
			w := newWorld(record.StatePending)
			row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{Phase: phase, RequestID: requestID, ToDir: rootDir})
			require.NoError(t, err)
			_, _, err = w.ledger.Append(t.Context(), threadID, row)
			require.NoError(t, err)

			require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

			got, err := w.records.Get(t.Context(), threadID)
			require.NoError(t, err)
			assert.Equal(t, rootDir, got.Cwd)
			require.Len(t, w.placement.placed, 1)
			assert.Empty(t, w.placement.placed[0].Placement.Folder)
		})
	}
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

func TestRegression_AMoveToAFolderThatIsGoneSaysSo(t *testing.T) {
	w := newWorld(record.StateReady)
	requestMove(t, w, runner.MoveRequested)
	w.faults["target"] = func() error {
		return problem.New(problem.NotFound, "folder store: no such folder")
	}

	require.ErrorIs(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""), record.ErrMoveTargetGone)

	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	failed, _ := state.FailedMove()
	assert.Equal(t, "The folder this chat was moving to is gone", failed.Reason)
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
