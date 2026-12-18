package pool_test

import (
	"testing"
	"time"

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
