package pool_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestIdleInstanceIsDeactivatedThenDropped(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)

	r.clock.next(t, ceiling.IdleUnload).fire <- time.Time{}

	require.Equal(t, rec.instance, <-r.opener.deactivated)
	require.Equal(t, rec.instance, <-r.opener.closed)
	next, nextDone := r.hold(pool.User)
	require.NotEqual(t, rec.instance, next.instance)
	finish(t, next, nextDone)
}

func TestIdleInstanceWithOpenHandlesStays(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)
	r.opener.instance(rec.instance).held.Store(true)

	r.clock.next(t, ceiling.IdleUnload).fire <- time.Time{}
	second := r.clock.next(t, ceiling.IdleUnload)
	r.opener.instance(rec.instance).held.Store(false)
	second.fire <- time.Time{}

	require.Equal(t, rec.instance, <-r.opener.deactivated)
	require.Equal(t, rec.instance, <-r.opener.closed)
}

func TestExtraUserInstanceDropsWhileBackgroundStays(t *testing.T) {
	r := newRig()
	background, backgroundDone := r.hold(pool.Background)
	finish(t, background, backgroundDone)
	r.clock.next(t, ceiling.IdleUnload)
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)
	finish(t, first, firstDone)
	firstTimer := r.clock.next(t, ceiling.IdleUnload)
	finish(t, second, secondDone)

	firstTimer.fire <- time.Time{}

	require.Equal(t, first.instance, <-r.opener.deactivated)
	require.Equal(t, first.instance, <-r.opener.closed)
	require.Empty(t, r.opener.closed)
}
