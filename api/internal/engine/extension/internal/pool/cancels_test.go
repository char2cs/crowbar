package pool_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestCancelsFailEveryCallOfOneTrace(t *testing.T) {
	r := newRig()
	first := r.callTraced(trace, pool.Slot)
	<-r.opener.started
	second := r.callTraced(trace, pool.User)
	<-r.opener.started

	require.NoError(t, r.pool.FailCall(context.Background(), trace, "denied"))

	require.ErrorIs(t, (<-first).err, fault.ErrFailed)
	require.ErrorIs(t, (<-second).err, fault.ErrFailed)
}

func TestCancelsForgetFinishedCalls(t *testing.T) {
	r := newRig()
	first := r.callTraced(trace, pool.Slot)
	firstRec := <-r.opener.started
	second := r.callTraced(trace, pool.User)
	secondRec := <-r.opener.started
	finish(t, firstRec, first)

	require.NoError(t, r.pool.FailCall(context.Background(), trace, "denied"))

	require.ErrorIs(t, (<-second).err, fault.ErrFailed)
	secondRec.finish <- nil
}

func TestCancelsLeaveUntracedCallsUnfailable(t *testing.T) {
	r := newRig()
	rec, done := r.hold(pool.Slot)

	err := r.pool.FailCall(context.Background(), trace, "denied")

	require.ErrorIs(t, err, fault.ErrNotFound)
	finish(t, rec, done)
}
