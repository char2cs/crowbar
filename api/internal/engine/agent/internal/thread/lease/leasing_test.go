package lease_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHolds() lease.Holds {
	return lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks())
}

func TestLiveHoldsAcquireRelease(t *testing.T) {
	holds := newHolds()
	hold, _, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	hold.Release()

	again, _, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	again.Release()
}

func TestLiveHoldsAcquireFailsOnCanceledContext(t *testing.T) {
	holds := newHolds()
	hold, _, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	defer hold.Release()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = holds.Acquire(ctx, "t1")
	require.ErrorIs(t, err, context.Canceled)
}

func TestLiveHoldsPreemptStopsWaiter(t *testing.T) {
	holds := newHolds()
	hold, _, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)

	waiting := make(chan error)
	go func() {
		other, _, acquireErr := holds.Acquire(context.Background(), "t1")
		if acquireErr == nil {
			other.Release()
		}
		waiting <- acquireErr
	}()
	preempted := make(chan func())
	go func() {
		release, preemptErr := holds.Preempt(context.Background(), "t1")
		assert.NoError(t, preemptErr)
		preempted <- release
	}()
	hold.Release()
	release := <-preempted
	release()
	if waitErr := <-waiting; waitErr != nil {
		require.ErrorIs(t, waitErr, record.ErrStopped)
	}
}

func TestLiveHoldsPreemptFailsOnCanceledContext(t *testing.T) {
	holds := newHolds()
	hold, _, err := holds.Acquire(context.Background(), "t1")
	require.NoError(t, err)
	defer hold.Release()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = holds.Preempt(ctx, "t1")
	require.ErrorIs(t, err, context.Canceled)
}
