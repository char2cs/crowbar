package pool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

var errRun = errors.New("run failed")

type runSpy struct {
	ran chan struct{}
	err error
}

func newRunSpy(
	err error,
) *runSpy {
	return &runSpy{ran: make(chan struct{}), err: err}
}

func (s *runSpy) run(
	context.Context,
) error {
	close(s.ran)
	return s.err
}

func (s *runSpy) started() bool {
	select {
	case <-s.ran:
		return true
	default:
		return false
	}
}

func TestExclusiveRunsWithNothingInFlight(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "run succeeds"},
		{name: "run error is returned", err: errRun},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			spy := newRunSpy(tt.err)

			err := r.pool.Exclusive(context.Background(), spy.run)

			require.ErrorIs(t, err, tt.err)
			require.True(t, spy.started())
		})
	}
}

func TestExclusiveWaitsForInFlightCalls(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)
	spy := newRunSpy(nil)
	exclusive := make(chan error, 1)
	go func() { exclusive <- r.pool.Exclusive(context.Background(), spy.run) }()

	require.False(t, spy.started())
	finish(t, rec, done)

	require.NoError(t, <-exclusive)
	require.True(t, spy.started())
}

func TestExclusiveCancelledWhileWaitingReopensAdmission(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)
	ctx, cancel := context.WithCancel(context.Background())
	exclusive := make(chan error, 1)
	go func() { exclusive <- r.pool.Exclusive(ctx, newRunSpy(nil).run) }()

	cancel()

	require.ErrorIs(t, <-exclusive, context.Canceled)
	finish(t, rec, done)
	next, nextDone := r.hold(pool.Slot)
	finish(t, next, nextDone)
}
