//go:build testhooks

package bus_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestIdleHoldsWhileAHandlerIsRunningAndWhileItsFollowUpsAreUnrelayed(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	started := make(chan struct{})
	release := make(chan struct{})
	var handled sync.WaitGroup
	handled.Add(2)
	var count int
	var mu sync.Mutex
	handler := func(
		ctx context.Context,
		f event.Fact,
	) error {
		defer handled.Done()
		mu.Lock()
		count++
		mu.Unlock()
		if f.ID != "first" {
			return nil
		}
		close(started)
		<-release
		return b.Publish(ctx, nil, fact("second"))
	}
	require.NoError(t, b.Subscribe(context.Background(), "slow", nil, handler))
	publishAll(t, b, "first")
	require.NoError(t, b.Drain(context.Background()))
	<-started
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	require.ErrorIs(t, b.Idle(cancelled), context.Canceled)
	close(release)
	require.NoError(t, b.Idle(context.Background()))

	handled.Wait()
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 2, count)
}

func TestIdleHoldsUntilTrackedWorkAndTheFactsItPublishedAreDone(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	got := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "after", nil, got.handle))
	done := b.Track()
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	require.ErrorIs(t, b.Idle(cancelled), context.Canceled)
	require.NoError(t, b.Publish(context.Background(), nil, fact("late")))
	done()

	require.NoError(t, b.Idle(context.Background()))
	require.Equal(t, []string{"late"}, got.ids(t, 1))
}

func TestIdleReturnsAtOnceWithoutWork(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	require.NoError(t, b.Subscribe(context.Background(), "quiet", nil, newInbox().handle))

	require.NoError(t, b.Idle(context.Background()))
}

func TestIdleSettlesForSignalsSentAfterClose(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	require.NoError(t, b.Close())
	b.Signal(event.Signal{Name: event.FsChanged, Target: "folder-a", Revision: 1})

	require.NoError(t, b.Idle(context.Background()))
}

func TestRestReturnsWhileAFailedDeliveryWaitsForItsRetry(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	failed := make(chan struct{}, 1)
	require.NoError(t, b.Subscribe(context.Background(), "failing", nil, func(
		context.Context,
		event.Fact,
	) error {
		failed <- struct{}{}
		return errors.New("refused")
	}))
	publishAll(t, b, "first")
	require.NoError(t, b.Drain(context.Background()))
	<-failed

	require.NoError(t, b.Rest(context.Background()))

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, b.Idle(cancelled), context.Canceled)
}
