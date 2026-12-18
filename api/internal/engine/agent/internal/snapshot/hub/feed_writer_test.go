package hub_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
)

func TestFeedLiveRowsAlreadyReplayedAreDeliveredOnce(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(feedfix.SeqRows(1, 3))
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	frames := feedfix.Take(t, out, 4)

	feed.Appended("t1", feedfix.SeqRows(2, 3))
	feed.Appended("t1", feedfix.SeqRows(4, 4))
	frames = append(frames, feedfix.Take(t, out, 1)...)

	assert.Equal(t, []int64{1, 2, 3, 4}, feedfix.SeqsOf(frames))
}
