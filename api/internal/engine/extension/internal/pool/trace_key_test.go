package pool_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

func TestWithTraceNamesTheCallItCarries(t *testing.T) {
	r := newRig()
	ctx := pool.WithTrace(context.Background(), "named")
	done := make(chan outcome, 1)
	go func() {
		results, err := r.pool.Call(ctx, pool.Slot, actionExport)
		done <- outcome{results: results, err: err}
	}()
	<-r.opener.started

	wrong := r.pool.FailCall(context.Background(), "other", "denied")
	require.ErrorIs(t, wrong, fault.ErrNotFound)
	require.NoError(t, r.pool.FailCall(context.Background(), "named", "denied"))

	require.ErrorIs(t, (<-done).err, fault.ErrFailed)
}
