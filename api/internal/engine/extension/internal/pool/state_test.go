package pool_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/stretchr/testify/require"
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

func TestCallRestartsTheIdleWindow(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)
	stale := r.clock.next(t, model.IdleUnload)

	next, nextDone := r.hold(pool.User)
	finish(t, next, nextDone)
	r.clock.next(t, model.IdleUnload)
	stale.fire <- time.Time{}

	require.NoError(t, r.pool.Close(t.Context()))
	require.Empty(t, r.opener.deactivated)
}

type exclusiveRun struct {
	inside chan struct{}
	leave  chan struct{}
	result chan error
}

func (e exclusiveRun) hold(
	context.Context,
) error {
	close(e.inside)
	<-e.leave
	return nil
}

func startExclusive(
	r *rig,
) (
	run exclusiveRun,
) {
	run = exclusiveRun{
		inside: make(chan struct{}),
		leave:  make(chan struct{}),
		result: make(chan error, 1),
	}
	go func() { run.result <- r.pool.Exclusive(context.Background(), run.hold) }()
	<-run.inside
	return run
}

func admitAsync(
	ctx context.Context,
	r *rig,
	path string,
) (
	blocked chan error,
) {
	blocked = make(chan error, 1)
	go func() { blocked <- admitVia(ctx, r, path) }()
	return blocked
}

func admitVia(
	ctx context.Context,
	r *rig,
	path string,
) (
	err error,
) {
	switch path {
	case "serve":
		_, err = r.pool.Serve(ctx, pool.Slot, actionExport)
	case "background":
		_, err = r.pool.Background(ctx, "target", actionExport)
	default:
		_, err = r.pool.Call(ctx, pool.Slot, actionExport)
	}
	return err
}

func TestGateBlocksAdmissionDuringExclusive(t *testing.T) {
	for _, path := range []string{"call", "serve", "background"} {
		t.Run(path, func(t *testing.T) {
			r := newRig()
			run := startExclusive(r)
			ctx, cancel := context.WithCancel(context.Background())
			blocked := admitAsync(ctx, r, path)

			cancel()

			require.ErrorIs(t, <-blocked, context.Canceled)
			require.Equal(t, 0, r.opener.opened())
			close(run.leave)
			require.NoError(t, <-run.result)
		})
	}
}

func TestGateAdmitsCallsAfterExclusiveEnds(t *testing.T) {
	r := newRig()
	run := startExclusive(r)
	done := r.call(pool.Slot)

	close(run.leave)

	require.NoError(t, <-run.result)
	finish(t, <-r.opener.started, done)
}

func TestGateSerialisesExclusiveRuns(t *testing.T) {
	r := newRig()
	run := startExclusive(r)
	second := newRunSpy(nil)
	secondResult := make(chan error, 1)
	go func() { secondResult <- r.pool.Exclusive(context.Background(), second.run) }()

	require.False(t, second.started())
	close(run.leave)

	require.NoError(t, <-run.result)
	require.NoError(t, <-secondResult)
	require.True(t, second.started())
}

func TestCancelsFailEveryCallOfOneTrace(t *testing.T) {
	r := newRig()
	first := r.callTraced(traceOne, pool.Slot)
	<-r.opener.started
	second := r.callTraced(traceOne, pool.User)
	<-r.opener.started

	require.NoError(t, r.pool.FailCall(context.Background(), traceOne, "denied"))

	require.ErrorIs(t, (<-first).err, model.ErrFailed)
	require.ErrorIs(t, (<-second).err, model.ErrFailed)
}

func TestCancelsForgetFinishedCalls(t *testing.T) {
	r := newRig()
	first := r.callTraced(traceOne, pool.Slot)
	firstRec := <-r.opener.started
	second := r.callTraced(traceOne, pool.User)
	secondRec := <-r.opener.started
	finish(t, firstRec, first)

	require.NoError(t, r.pool.FailCall(context.Background(), traceOne, "denied"))

	require.ErrorIs(t, (<-second).err, model.ErrFailed)
	secondRec.finish <- nil
}

func TestCancelsLeaveUntracedCallsUnfailable(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)

	err := r.pool.FailCall(context.Background(), traceOne, "denied")

	require.ErrorIs(t, err, model.ErrNotFound)
	finish(t, rec, done)
}
