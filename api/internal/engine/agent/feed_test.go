package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
