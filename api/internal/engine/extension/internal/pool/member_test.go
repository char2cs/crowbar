package pool_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestCallRestartsTheIdleWindow(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.User)
	finish(t, rec, done)
	stale := r.clock.next(t, ceiling.IdleUnload)

	next, nextDone := r.hold(pool.User)
	finish(t, next, nextDone)
	r.clock.next(t, ceiling.IdleUnload)
	stale.fire <- time.Time{}

	require.NoError(t, r.pool.Close(t.Context()))
	require.Empty(t, r.opener.deactivated)
}
