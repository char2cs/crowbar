package pool_test

import (
	"context"
	"testing"

	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

const trace domaintrace.ID = "trace-1"

func (r *rig) callTraced(
	id domaintrace.ID,
	lane pool.Lane,
) (
	done chan outcome,
) {
	done = make(chan outcome, 1)
	ctx := pool.WithTrace(context.Background(), id)
	go func() {
		results, err := r.pool.Call(ctx, lane, actionExport)
		done <- outcome{results: results, err: err}
	}()
	return done
}

func (r *rig) finishedTrace(
	t *testing.T,
) {
	t.Helper()
	done := r.callTraced(trace, pool.Slot)
	finish(t, <-r.opener.started, done)
}

func TestFailCallEndsTheTracedCallWithTheReason(t *testing.T) {
	r := newRig()
	done := r.callTraced(trace, pool.Slot)
	<-r.opener.started

	require.NoError(t, r.pool.FailCall(context.Background(), trace, "needs approval"))

	got := <-done
	require.ErrorIs(t, got.err, model.ErrFailed)
	require.ErrorContains(t, got.err, "needs approval")
}

func TestFailCallLeavesOtherTracesRunning(t *testing.T) {
	r := newRig()
	other := r.callTraced("trace-2", pool.User)
	otherRec := <-r.opener.started
	done := r.callTraced(trace, pool.Slot)
	<-r.opener.started

	require.NoError(t, r.pool.FailCall(context.Background(), trace, "denied"))

	require.ErrorIs(t, (<-done).err, model.ErrFailed)
	finish(t, otherRec, other)
}

func TestFailCallNeverCalledTrace(t *testing.T) {
	r := newRig()

	err := r.pool.FailCall(context.Background(), trace, "late")

	require.ErrorIs(t, err, model.ErrNotFound)
}

func TestFailCallFinishedTrace(t *testing.T) {
	r := newRig()
	r.finishedTrace(t)

	err := r.pool.FailCall(context.Background(), trace, "late")

	require.ErrorIs(t, err, model.ErrNotFound)
}
