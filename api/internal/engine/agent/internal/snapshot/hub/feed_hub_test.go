package hub_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestFeedLiveDeltasReachOnlyTheirThread(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	feedfix.Take(t, out, 1)

	feed.Delta("t2", transcript.AliasLedgerFeedDelta{ID: "elsewhere"})
	live := transcript.AliasLedgerFeedDelta{ID: "m1", Stream: "answer", N: 3, Text: "c"}
	feed.Delta("t1", live)

	assert.Equal(t, frame.Frame{Type: frame.Delta, Delta: &live}, feedfix.Take(t, out, 1)[0])
}

func TestFeedGoneEndsFeedsAfterWhatWasQueued(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	feedfix.Take(t, out, 1)

	feed.Appended("t1", feedfix.SeqRows(1, 1))
	feed.Gone("t1")
	feed.Appended("t1", feedfix.SeqRows(2, 2))

	frames := feedfix.Drain(out)
	assert.Equal(t, []int64{1}, feedfix.SeqsOf(frames))
	assert.Equal(t, frame.Frame{Type: frame.Deleted}, frames[len(frames)-1])
}

func TestFeedEveryFeedOfAThreadReceivesTheRows(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(nil)
	first, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	second, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	feedfix.Take(t, first, 1)
	feedfix.Take(t, second, 1)

	feed.Appended("t1", feedfix.SeqRows(1, 2))

	assert.Equal(t, []int64{1, 2}, feedfix.SeqsOf(feedfix.Take(t, first, 2)))
	assert.Equal(t, []int64{1, 2}, feedfix.SeqsOf(feedfix.Take(t, second, 2)))
}

func TestFeedSubscriberOverflowResyncsFromTheLastRowSent(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	feedfix.Take(t, out, 1)

	feed.Appended("t1", feedfix.SeqRows(1, 1030))

	frames := feedfix.Drain(out)
	last := frames[len(frames)-1]
	assert.Equal(t, frame.Resync, last.Type)
	assert.Equal(t, int64(len(frames)-1), last.Seq)
	assert.Less(t, len(frames), 1030)
}
