package snapshot_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
)

func TestFeedSubscribeEndsWhenItsContextEnds(t *testing.T) {
	feed, _, _ := newFeed(nil)
	ctx, cancel := context.WithCancel(t.Context())
	out, err := feed.Subscribe(ctx, "t1", 0, 0)
	require.NoError(t, err)
	take(t, out, 1)

	cancel()

	assert.Empty(t, drain(out))
}

func TestFeedSubscribeThreadDeletedWhileOpeningEndsDeleted(t *testing.T) {
	feed, _, threads := newFeed(nil)
	threads.absent = 1

	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.NoError(t, err)
	assert.Equal(t, []snapshot.Frame{{Type: snapshot.FrameDeleted}}, drain(out))
}

func TestFeedSubscribeAttachFailureFailsTheFeed(t *testing.T) {
	feed, led, _ := newFeed(seqRows(1, 1))
	led.readEr = errors.New("disk gone")

	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)

	require.NoError(t, err)
	assert.Equal(t, []snapshot.Frame{{Type: snapshot.FrameFailed}}, drain(out))
}

func TestFeedSubscribeFeedFailsOnlyWhileItsContextLives(t *testing.T) {
	feed, led, _ := newFeed(seqRows(1, 1))
	led.readEr = errors.New("disk gone")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	out, err := feed.Subscribe(ctx, "t1", 0, 0)

	require.NoError(t, err)
	assert.Empty(t, drain(out))
}
