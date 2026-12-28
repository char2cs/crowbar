package pool_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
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

func diff() pool.Demand {
	return pool.Demand{Lane: pool.User, Kind: "git.diff"}
}

func status() pool.Demand {
	return pool.Demand{Lane: pool.User, Kind: "git.status"}
}

func (r *rig) holdTwoDiffs(
	t *testing.T,
) (
	held [2]record,
	done [2]<-chan outcome,
) {
	t.Helper()
	done[0] = r.ask(diff())
	held[0] = <-r.opener.started
	done[1] = r.ask(diff())
	r.clock.next(t, ceiling.UserLaneWait).fire <- time.Time{}
	held[1] = <-r.opener.started
	return held, done
}

func TestOneKindOfCallLeavesAnInstanceForTheOthers(t *testing.T) {
	r := newRig()
	held, done := r.holdTwoDiffs(t)

	third := r.ask(diff())
	other := r.ask(status())

	r.clock.next(t, ceiling.UserLaneWait).fire <- time.Time{}
	served := <-r.opener.started
	finish(t, served, other)
	require.Equal(t, 3, r.opener.opened())
	require.Empty(t, r.opener.started, "a third call of one kind waits even beside an idle instance")
	finish(t, held[0], done[0])
	next := <-r.opener.started
	require.Equal(t, held[0].instance, next.instance)
	finish(t, next, third)
	finish(t, held[1], done[1])
}

func TestAServedCallOfAFullKindIsRefused(t *testing.T) {
	r := newRig()
	held, done := r.holdTwoDiffs(t)

	_, err := r.pool.Caller.Serve(t.Context(), diff(), actionExport)

	require.Equal(t, "busy", reason(t, err))
	finish(t, held[0], done[0])
	finish(t, held[1], done[1])
}

func trapped() error {
	return &crash.Error{Action: actionExport, Cause: errors.New("unreachable")}
}

func (r *rig) closed(
	t *testing.T,
) {
	t.Helper()
	require.NoError(t, r.pool.Lifecycle.Close(t.Context()))
}

func TestACrashGivesItsPlaceToTheFirstInLine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig()
		defer r.closed(t)
		held, done := r.holdTwoDiffs(t)
		first := r.ask(diff(), "first")
		synctest.Wait()
		second := r.ask(diff(), "second")
		synctest.Wait()

		held[0].finish <- trapped()

		require.Error(t, (<-done[0]).err)
		synctest.Wait()
		require.Empty(t, r.clock.armed, "the first in line waited before, it does not wait again")
		next := <-r.opener.started
		require.Equal(t, []any{"first"}, next.args)
		require.NotEqual(t, held[0].instance, next.instance)
		finish(t, next, first)
		finish(t, <-r.opener.started, second)
		finish(t, held[1], done[1])
	})
}

func (r *rig) askUntilLeft(
	ctx context.Context,
) (
	left chan outcome,
) {
	left = make(chan outcome, 1)
	go func() {
		results, err := r.pool.Caller.Call(ctx, anyOn(pool.Slot), actionExport, "left")
		left <- outcome{results: results, err: err}
	}()
	return left
}

func (r *rig) startedWith(
	arg string,
) (
	rec record,
) {
	for rec = range r.opener.started {
		if slices.Contains(rec.args, any(arg)) {
			return rec
		}
	}
	return rec
}

func (r *rig) crashWhileTheFirstInLineLeaves(
	t *testing.T,
) {
	t.Helper()
	held, done := r.hold(pool.Slot)
	ctx, leave := context.WithCancel(t.Context())
	left := r.askUntilLeft(ctx)
	synctest.Wait()
	next := r.call(pool.Slot, "next")
	synctest.Wait()

	held.finish <- trapped()
	leave()

	require.Error(t, (<-done).err)
	require.ErrorIs(t, (<-left).err, context.Canceled)
	finish(t, r.startedWith("next"), next)
}

func TestAPlaceHandedToACallThatLeavesGoesToTheNext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig()
		defer r.closed(t)
		for range 50 {
			r.crashWhileTheFirstInLineLeaves(t)
		}
	})
}
