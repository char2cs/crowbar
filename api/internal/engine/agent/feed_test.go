package agent_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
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

	_, ok := w.agent.Feed().Telemetry(t.Context(), "t1")

	assert.False(t, ok)
}

func TestFeedTelemetry_WithholdsTheReportOfAThreadOnASurfaceWithoutTelemetry(t *testing.T) {
	tests := []struct {
		name    string
		surface string
		want    bool
	}{
		{name: "chat surface carries telemetry", surface: agent.SurfaceChat, want: true},
		{name: "terminal surface carries none", surface: agent.SurfaceTerminal, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			_, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
				ID: "t1", SpaceID: spaceID, Folder: folderKey, Prompt: "hello", ProviderID: "codex", Surface: tt.surface,
			})
			require.NoError(t, err)
			agent.StagesOf(w.agent).Telemetry.Set(t.Context(), "t1", model.Telemetry{})

			_, ok := w.agent.Feed().Telemetry(t.Context(), "t1")

			assert.Equal(t, tt.want, ok)
		})
	}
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
	for frame := range frames {
		if frame.Type == snapshot.FrameReady {
			break
		}
	}
	row, err := ledger.NewRow(ledger.KindMove, "", "", ledger.Move{Phase: ledger.MoveRequested, RequestID: requestID})
	require.NoError(t, err)

	_, _, err = w.ledger.Append(ctx, "t1", row)

	require.NoError(t, err)
	frame := <-frames
	assert.Equal(t, snapshot.FrameRow, frame.Type)
	require.NotNil(t, frame.Row)
	assert.Equal(t, ledger.KindMove, frame.Row.Kind)
}
