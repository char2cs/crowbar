package pool_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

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
