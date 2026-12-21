package agent_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
)

func TestFeedSnapshot_ReturnsTheThreadWithItsLiveState(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	snap, err := w.agent.Feed().Snapshot(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "t1", snap.Record.ID)
	_, missing := w.agent.Feed().Snapshot(t.Context(), "nope")
	require.Error(t, missing)
}

func TestFeedSnapshot_FollowsTheRecordAfterItIsEdited(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Feed().Snapshot(t.Context(), "t1")
	require.NoError(t, err)

	require.NoError(t, w.agent.Threads().SetPermissionLevel(t.Context(), "t1", "trusted"))

	snap, err := w.agent.Feed().Snapshot(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, "trusted", snap.Record.PermissionLevel)
	assert.True(t, snap.Record.PermissionLevelExplicit)
}

func TestFeedSnapshot_RefusesAThreadAfterItIsDeleted(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Feed().Snapshot(t.Context(), "t1")
	require.NoError(t, err)

	_, err = w.agent.Threads().Delete(t.Context(), "t1")
	require.NoError(t, err)

	_, err = w.agent.Feed().Snapshot(t.Context(), "t1")
	require.Error(t, err)
}

func TestFeedSubscribe_OpensAFrameStreamForAThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	frames, err := w.agent.Feed().Subscribe(t.Context(), "t1", 0, 1000)

	require.NoError(t, err)
	assert.NotNil(t, frames)
}

func TestFeedTelemetry_HasNothingBeforeARunnerReports(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	_, ok := w.agent.Feed().Telemetry("t1")

	assert.False(t, ok)
}

func TestFeedHandoff_AssemblesAnEmptyThread(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	text, err := w.agent.Feed().Handoff(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, text)
}

func TestFeedRowsRowAndBlob_ReadTheThreadsLedger(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	page, rowsErr := w.agent.Feed().Rows(t.Context(), "t1", 1, 1000)
	_, rowErr := w.agent.Feed().Row(t.Context(), "t1", 1)
	_, blobErr := w.agent.Feed().Blob(t.Context(), "t1", "ref")

	require.NoError(t, rowsErr)
	assert.Empty(t, page.Rows)
	require.Error(t, rowErr)
	require.Error(t, blobErr)
}

func TestFeedSubscribe_ReceivesARowFrameAfterATranscriptWrite(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	frames, err := w.agent.Feed().Subscribe(ctx, "t1", 0, 1000)
	require.NoError(t, err)
	for frameValue := range frames {
		if frameValue.Type == frame.Ready {
			break
		}
	}
	row, err := ledger.NewRow(ledger.KindMove, "", "", runner.Move{Phase: runner.MoveRequested, RequestID: requestID})
	require.NoError(t, err)

	_, _, err = w.ledger.Append(ctx, "t1", row)

	require.NoError(t, err)
	frameValue := <-frames
	for frameValue.Type == frame.Live {
		frameValue = <-frames
	}
	assert.Equal(t, frame.Row, frameValue.Type)
	require.NotNil(t, frameValue.Row)
	assert.Equal(t, ledger.KindMove, frameValue.Row.Kind)
}
