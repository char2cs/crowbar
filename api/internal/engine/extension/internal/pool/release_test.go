package pool_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestCrashedInstanceIsDiscarded(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "trap", err: &runtime.CrashError{Action: actionExport, Cause: errors.New("unreachable")}},
		{name: "cpu budget", err: runtime.ErrCPUBudget},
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
