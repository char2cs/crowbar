//go:build testhooks

package bus_test

import (
	"context"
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
	handler := func(ctx context.Context, f event.Fact) error {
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

func TestIdleReturnsAtOnceWithoutWork(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	require.NoError(t, b.Subscribe(context.Background(), "quiet", nil, newInbox().handle))

	require.NoError(t, b.Idle(context.Background()))
}

func TestIdleSettlesAfterCoalescedSignals(
	t *testing.T,
) {
	r := newRig()
	b := r.open(t)
	for i := range 200 {
		sig := event.Signal{Name: event.FsChanged, Target: "folder-a", Revision: uint64(i)}
		b.Signal(sig)
		b.Signal(sig)
	}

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
