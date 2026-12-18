package hub_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
)

func TestFeedSubscribeEndsWhenItsContextEnds(t *testing.T) {
	feed, _, _ := feedfix.NewFeed(nil)
	ctx, cancel := context.WithCancel(t.Context())
	out, err := feed.Subscribe(ctx, "t1", 0, 0)
	require.NoError(t, err)
	feedfix.Take(t, out, 1)

	cancel()

	assert.Empty(t, feedfix.Drain(out))
}

func TestFeedSubscribeThreadDeletedWhileOpeningEndsDeleted(t *testing.T) {
	feed, _, threads := feedfix.NewFeed(nil)
	threads.Absent = 1

	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.NoError(t, err)
	assert.Equal(t, []frame.Frame{{Type: frame.Deleted}}, feedfix.Drain(out))
}

func TestFeedSubscribeAttachFailureFailsTheFeed(t *testing.T) {
	feed, led, _ := feedfix.NewFeed(feedfix.SeqRows(1, 1))
	led.ReadEr = errors.New("disk gone")

	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.NoError(t, err)
	assert.Equal(t, []frame.Frame{{Type: frame.Failed}}, feedfix.Drain(out))
}

func TestFeedSubscribeFeedFailsOnlyWhileItsContextLives(t *testing.T) {
	feed, led, _ := feedfix.NewFeed(feedfix.SeqRows(1, 1))
	led.ReadEr = errors.New("disk gone")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	out, err := feed.Subscribe(ctx, "t1", 0, 0)

	require.NoError(t, err)
	assert.Empty(t, feedfix.Drain(out))
}
