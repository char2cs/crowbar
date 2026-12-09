package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFeedLiveRowsAlreadyReplayedAreDeliveredOnce(t *testing.T) {
	feed, _, _ := newFeed(seqRows(1, 3))
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	frames := take(t, out, 4)

	feed.Appended("t1", seqRows(2, 3))
	feed.Appended("t1", seqRows(4, 4))
	frames = append(frames, take(t, out, 1)...)

	assert.Equal(t, []int64{1, 2, 3, 4}, seqsOf(frames))
}
