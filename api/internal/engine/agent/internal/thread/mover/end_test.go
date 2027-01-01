package mover_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

const unfinished = "Crowbar could not finish the move; the chat stays where it was"

func origin() *folder.Placement {
	return &folder.Placement{Folder: "f1", ParentThread: "parent", Order: 2}
}

type brokenStep struct {
	name  string
	state string
	step  string
	fault func() error
}

func (b brokenStep) run(
	t *testing.T,
) {
	w := newWorld(b.state)
	w.placement.at = origin()
	requestMove(t, w, runner.MoveRequested)
	w.faults[b.step] = b.fault

	applyBroken(t, w)

	requireFailed(t, w, unfinished)
	requireMovesAgain(t, w)
}

func brokenSteps(
	name string,
	fault func() error,
) (
	cases []brokenStep,
) {
	for _, step := range []string{"record", "target", "path", "standing", "begin", "place", "cwd", "finish"} {
		cases = append(cases,
			brokenStep{name: "a working thread: " + step + " " + name, state: record.StateReady, step: step, fault: fault},
			brokenStep{name: "a new thread: " + step + " " + name, state: record.StatePending, step: step, fault: fault})
	}
	return cases
}

func TestMoverApplyMove_AMoveThatFailsAtAnyStepEnds(t *testing.T) {
	failed := brokenSteps("fails", func() error { return errors.New("disk") })
	cancelled := brokenSteps("is cancelled", func() error { return context.Canceled })
	panicked := brokenSteps("panics", func() error { return errors.New(strings.Repeat("x", -1)) })
	for _, tc := range slices.Concat(failed, cancelled, panicked) {
		t.Run(tc.name, tc.run)
	}
}

func applyBroken(
	t *testing.T,
	w *world,
) {
	t.Helper()
	defer func() { _ = recover() }()
	require.Error(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))
}

func requireFailed(
	t *testing.T,
	w *world,
	reason string,
) {
	t.Helper()
	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
	assert.Equal(t, reason, state.Summary().MoveFailed)
	assert.Equal(t, origin(), w.placement.at)
	assert.Equal(t, folderDir, w.records.rows[threadID].Cwd)
}

func requireMovesAgain(
	t *testing.T,
	w *world,
) {
	t.Helper()
	requestMove(t, w, runner.MoveRequested)
	require.NoError(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))
	assert.Equal(t, targetDir, w.records.rows[threadID].Cwd)
	assert.Equal(t, targetKey, w.placement.at.Folder)
}

func TestMoverApplyMove_AMoveThatFailsAfterARestartEndsTheSame(t *testing.T) {
	for _, step := range []string{"place", "cwd", "finish"} {
		t.Run(step, func(t *testing.T) {
			w := newWorld(record.StateReady)
			leaveHalfDone(t, w)
			w.faults[step] = failsWith(problem.New(problem.NotFound, "no such folder"))

			require.Error(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

			requireFailed(t, w, "no such folder")
			requireMovesAgain(t, w)
		})
	}
}

func failsWith(
	err error,
) func() error {
	return func() error {
		return err
	}
}

func leaveHalfDone(
	t *testing.T,
	w *world,
) {
	t.Helper()
	left := runner.Move{
		Phase: runner.MoveApplying, RequestID: requestID, To: targetKey, FromDir: folderDir, ToDir: targetDir,
	}.Leaving(origin())
	row, err := ledger.NewRow(ledger.KindMove, "", "", left)
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, row)
	require.NoError(t, err)
	w.placement.at = &folder.Placement{Folder: targetKey}
}

func TestMoverApplyMove_AThreadThatNeverWorkedGoesBackToNoDirectory(t *testing.T) {
	w := newWorld(record.StatePending)
	w.records.rows[threadID] = record.Record{ID: threadID, SpaceID: spaceID, State: record.StatePending}
	requestMove(t, w, runner.MoveRequested)
	w.faults["finish"] = func() error { return errors.New("disk") }

	require.Error(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""))

	assert.Empty(t, w.records.rows[threadID].Cwd)
}

func TestMoverApplyMove_AMoveStaysOpenWhileItWaitsOrTheEngineStops(t *testing.T) {
	tests := []struct {
		name string
		step string
		err  error
	}{
		{"its thread works again", "begin", ledger.ErrMoveWaits},
		{"its folder is being made", "target", record.ErrMoveTargetBusy},
		{"the engine stops before it", "begin", asynxModels.ErrShuttingDown},
		{"the engine stops in the middle", "cwd", asynxModels.ErrShuttingDown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(record.StateReady)
			requestMove(t, w, runner.MoveRequested)
			w.faults[tc.step] = failsWith(tc.err)

			require.ErrorIs(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""), tc.err)

			state, err := w.ledger.State(t.Context(), threadID)
			require.NoError(t, err)
			_, open := state.PendingMove()
			assert.True(t, open)
		})
	}
}

func TestMoverApplyMove_AFailureThatCannotBeUndoneIsReportedAndStillEnds(t *testing.T) {
	w := newWorld(record.StateReady)
	w.placement.at = origin()
	requestMove(t, w, runner.MoveRequested)
	errStuck := errors.New("stuck")
	w.faults["finish"] = func() error {
		w.faults["place"] = func() error { return errStuck }
		return errors.New("disk")
	}

	require.ErrorIs(t, w.moving.ApplyMove(t.Context(), threadID, requestID, ""), errStuck)

	state, err := w.ledger.State(t.Context(), threadID)
	require.NoError(t, err)
	_, open := state.PendingMove()
	assert.False(t, open)
}
