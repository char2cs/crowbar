package feed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
)

func TestFramesRouteDeltasToTheFeed(t *testing.T) {
	feedValue, _, _ := feedfix.NewFeed(nil)
	out, err := feedValue.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-out
	frames := feed.NewFrames(feedValue)
	delta := session.FeedDelta{ID: "m1", Stream: "answer", N: 1, Text: "a"}

	frames.FeedDelta("t1", delta)

	assert.Equal(t, frame.Frame{Type: frame.Delta, Delta: &delta}, <-out)
}
