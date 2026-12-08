package pool_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestLaneLimits(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{name: "slot lane opens while user and background are busy", run: slotOpensBesideBusyLanes},
		{name: "user lane stops at three with background live", run: userStopsAtSharedLimit},
		{name: "background cannot open when user lane holds three", run: backgroundBlockedByUsers},
		{name: "hard cap of four live instances", run: hardCap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig())
		})
	}
}

func slotOpensBesideBusyLanes(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	user, userDone := r.hold(pool.User)
	background, backgroundDone := r.hold(pool.Background)
	slot, slotDone := r.hold(pool.Slot)

	require.Equal(t, 3, r.opener.opened())
	finish(t, user, userDone)
	finish(t, background, backgroundDone)
	finish(t, slot, slotDone)
}

func userStopsAtSharedLimit(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	background, backgroundDone := r.hold(pool.Background)
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)

	refused := <-r.serve(pool.User, actionExport)

	require.Equal(t, "busy", reason(t, refused.err))
	require.Equal(t, 3, r.opener.opened())
	finish(t, background, backgroundDone)
	finish(t, first, firstDone)
	finish(t, second, secondDone)
}

func backgroundBlockedByUsers(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)
	third, thirdDone := r.holdAfterDelay(t)

	refused := <-r.serve(pool.Background, eventExport)

	require.Equal(t, "busy", reason(t, refused.err))
	finish(t, first, firstDone)
	finish(t, second, secondDone)
	finish(t, third, thirdDone)
}

func hardCap(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	slot, slotDone := r.hold(pool.Slot)
	background, backgroundDone := r.hold(pool.Background)
	first, firstDone := r.hold(pool.User)
	second, secondDone := r.holdAfterDelay(t)

	refused := <-r.serve(pool.User, actionExport)

	require.Equal(t, 4, r.opener.opened())
	require.Equal(t, "busy", reason(t, refused.err))
	finish(t, slot, slotDone)
	finish(t, background, backgroundDone)
	finish(t, first, firstDone)
	finish(t, second, secondDone)
}
