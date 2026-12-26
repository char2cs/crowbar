package feed_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"
)

type oneThread struct{}

func (oneThread) Get(
	_ context.Context,
	threadID string,
) (
	snapshot.Thread,
	error,
) {
	if threadID != "t1" {
		return snapshot.Thread{}, errors.New("no such thread")
	}
	return snapshot.Thread{Record: record.Record{ID: threadID}}, nil
}

type openStream struct{}

func (openStream) Subscribe(
	context.Context,
	string,
	int64,
	int64,
) (
	<-chan frame.Frame,
	error,
) {
	return make(chan frame.Frame), nil
}

type emptyLedger struct{}

func (emptyLedger) Blob(
	context.Context,
	string,
	string,
) (
	[]byte,
	error,
) {
	return nil, errors.New("no such blob")
}

func (emptyLedger) Rows(
	context.Context,
	string,
	int64,
	int64,
) (
	frame.RowsPage,
	error,
) {
	return frame.RowsPage{}, nil
}

func (emptyLedger) Row(
	context.Context,
	string,
	int64,
) (
	ledger.Row,
	error,
) {
	return ledger.Row{}, errors.New("no such row")
}

type silentTelemetry struct{}

func (silentTelemetry) Set(
	context.Context,
	string,
	telemetry.Telemetry,
) {
}

func (silentTelemetry) Get(
	string,
) (
	telemetry.Telemetry,
	bool,
) {
	return telemetry.Telemetry{}, false
}

func (silentTelemetry) Forget(
	context.Context,
	string,
) {
}

type emptyHandoff struct{}

func (emptyHandoff) AssembleHandoff(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "", nil
}

func (emptyHandoff) ThreadContext(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "", nil
}

func newFeed() feed.Feed {
	return feed.New(feed.Deps{
		Threads:   oneThread{},
		Streaming: openStream{},
		Reading:   emptyLedger{},
		Telemetry: silentTelemetry{},
		Handoff:   emptyHandoff{},
	})
}

func TestFeedSnapshot_ReturnsTheThreadWithItsLiveState(t *testing.T) {
	built := newFeed()

	snap, err := built.Snapshot(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "t1", snap.Record.ID)
	_, missing := built.Snapshot(t.Context(), "nope")
	require.Error(t, missing)
}

func TestFeedSubscribe_OpensAFrameStreamForAThread(t *testing.T) {
	frames, err := newFeed().Subscribe(t.Context(), "t1", 0, 1000)

	require.NoError(t, err)
	assert.NotNil(t, frames)
}

func TestFeedTelemetry_HasNothingBeforeARunnerReports(t *testing.T) {
	_, ok := newFeed().Telemetry("t1")

	assert.False(t, ok)
}

func TestFeedHandoff_AssemblesAnEmptyThread(t *testing.T) {
	text, err := newFeed().Handoff(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, text)
}

func TestFeedRowsRowAndBlob_ReadTheThreadsLedger(t *testing.T) {
	built := newFeed()

	page, rowsErr := built.Rows(t.Context(), "t1", 1, 1000)
	_, rowErr := built.Row(t.Context(), "t1", 1)
	_, blobErr := built.Blob(t.Context(), "t1", "ref")

	require.NoError(t, rowsErr)
	assert.Empty(t, page.Rows)
	require.Error(t, rowErr)
	require.Error(t, blobErr)
}
