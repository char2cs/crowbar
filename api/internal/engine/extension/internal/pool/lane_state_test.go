package pool_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestCallReturnsResultsAndReusesIdleInstance(t *testing.T) {
	r := newRig()

	for range 2 {
		rec, done := r.hold(pool.User)
		require.Equal(t, 1, rec.instance)
		rec.finish <- nil
		require.Equal(t, []any{actionExport}, (<-done).results)
	}

	require.Equal(t, 1, r.opener.opened())
}

func TestCancelledWaiterLeavesWithoutHoldingAnInstance(t *testing.T) {
	r := newRig()
	first, firstDone := r.hold(pool.Slot)
	ctx, cancel := context.WithCancel(context.Background())
	failed := make(chan error, 1)
	go func() {
		_, err := r.pool.Call(ctx, pool.Slot, actionExport)
		failed <- err
	}()

	cancel()

	require.ErrorIs(t, <-failed, context.Canceled)
	finish(t, first, firstDone)
	next, nextDone := r.hold(pool.Slot)
	require.Equal(t, first.instance, next.instance)
	finish(t, next, nextDone)
}
