package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestFeedLiveDeltasReachOnlyTheirThread(t *testing.T) {
	feed, _, _ := newFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	take(t, out, 1)

	feed.Delta("t2", transcript.AliasLedgerFeedDelta{ID: "elsewhere"})
	live := transcript.AliasLedgerFeedDelta{ID: "m1", Stream: "answer", N: 3, Text: "c"}
	feed.Delta("t1", live)

	assert.Equal(t, snapshot.Frame{Type: snapshot.FrameDelta, Delta: &live}, take(t, out, 1)[0])
}

func TestFeedGoneEndsFeedsAfterWhatWasQueued(t *testing.T) {
	feed, _, _ := newFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	take(t, out, 1)

	feed.Appended("t1", seqRows(1, 1))
	feed.Gone("t1")
	feed.Appended("t1", seqRows(2, 2))

	frames := drain(out)
	assert.Equal(t, []int64{1}, seqsOf(frames))
	assert.Equal(t, snapshot.Frame{Type: snapshot.FrameDeleted}, frames[len(frames)-1])
}

func TestFeedEveryFeedOfAThreadReceivesTheRows(t *testing.T) {
	feed, _, _ := newFeed(nil)
	first, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	second, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	take(t, first, 1)
	take(t, second, 1)

	feed.Appended("t1", seqRows(1, 2))

	assert.Equal(t, []int64{1, 2}, seqsOf(take(t, first, 2)))
	assert.Equal(t, []int64{1, 2}, seqsOf(take(t, second, 2)))
}

func TestFeedSubscriberOverflowResyncsFromTheLastRowSent(t *testing.T) {
	feed, _, _ := newFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	take(t, out, 1)

	feed.Appended("t1", seqRows(1, 1030))

	frames := drain(out)
	last := frames[len(frames)-1]
	assert.Equal(t, snapshot.FrameResync, last.Type)
	assert.Equal(t, int64(len(frames)-1), last.Seq)
	assert.Less(t, len(frames), 1030)
}
