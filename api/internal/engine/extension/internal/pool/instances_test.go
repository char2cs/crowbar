package pool_test

import (
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestServeFailsAtOnceWhenItsLaneCannotOpen(t *testing.T) {
	tests := []struct {
		name string
		lane pool.Lane
	}{
		{name: "slot lane busy", lane: pool.Slot},
		{name: "background lane busy", lane: pool.Background},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			rec, done := r.hold(tt.lane)

			refused := <-r.serve(tt.lane, actionExport)

			require.Equal(t, "busy", reason(t, refused.err))
			finish(t, rec, done)
		})
	}
}

func TestServeOnUserLaneWaitsTheDelayBeforeOpening(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)

	served := r.serve(pool.User, actionExport)
	timer := r.clock.next(t, ceiling.UserLaneWait)

	require.Equal(t, 1, r.opener.opened())
	timer.fire <- time.Time{}
	second := <-r.opener.started
	require.Equal(t, 2, second.instance)
	second.finish <- nil
	require.NoError(t, (<-served).err)
	finish(t, rec, done)
}

func TestUserAndAgentCallsNeverQueueBehindBackground(t *testing.T) {
	r := newRig()
	background, backgroundDone := r.hold(pool.Background)

	user, userDone := r.hold(pool.User)

	require.NotEqual(t, background.instance, user.instance)
	finish(t, user, userDone)
	finish(t, background, backgroundDone)
}

func TestEachWaitingCallIsTimedSeparately(t *testing.T) {
	r := newRig()
	first, firstDone := r.hold(pool.User)

	secondDone := r.call(pool.User)
	secondTimer := r.clock.next(t, ceiling.UserLaneWait)
	thirdDone := r.call(pool.User)
	thirdTimer := r.clock.next(t, ceiling.UserLaneWait)

	secondTimer.fire <- time.Time{}
	second := <-r.opener.started
	thirdTimer.fire <- time.Time{}
	third := <-r.opener.started

	require.Equal(t, 3, r.opener.opened())
	finish(t, first, firstDone)
	finish(t, second, secondDone)
	finish(t, third, thirdDone)
}

func TestWaiterReceivesFreedInstanceBeforeDelayEnds(t *testing.T) {
	r := newRig()
	first, firstDone := r.hold(pool.User)
	waiting := r.call(pool.User)
	r.clock.next(t, ceiling.UserLaneWait)

	finish(t, first, firstDone)

	second := <-r.opener.started
	require.Equal(t, first.instance, second.instance)
	finish(t, second, waiting)
	require.Equal(t, 1, r.opener.opened())
}

func TestCrashedInstanceIsDiscarded(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "trap", err: &crash.Error{Action: actionExport, Cause: errors.New("unreachable")}},
		{name: "cpu budget", err: budget.ErrCPUBudget},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			rec, done := r.hold(pool.User)
			rec.finish <- tt.err

			require.ErrorIs(t, (<-done).err, tt.err)
			require.Equal(t, rec.instance, <-r.opener.closed)
			next, nextDone := r.hold(pool.User)
			require.NotEqual(t, rec.instance, next.instance)
			finish(t, next, nextDone)
		})
	}
}

func TestOrdinaryFailureKeepsTheInstance(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	rec.finish <- errors.New("failed")
	require.Error(t, (<-done).err)

	next, nextDone := r.hold(pool.User)

	require.Equal(t, rec.instance, next.instance)
	finish(t, next, nextDone)
}

func TestQueuedCallsRunWhenTheLaneInstanceFrees(t *testing.T) {
	r := newRig()
	first, firstDone := r.hold(pool.Slot)
	waiting := r.call(pool.Slot)

	finish(t, first, firstDone)

	second := <-r.opener.started
	require.Equal(t, first.instance, second.instance)
	finish(t, second, waiting)
}
