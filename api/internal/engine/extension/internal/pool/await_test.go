package pool_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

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
