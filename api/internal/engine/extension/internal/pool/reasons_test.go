package pool_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestCallRejectsUnknownLane(t *testing.T) {
	tests := []struct {
		name string
		lane pool.Lane
	}{
		{name: "negative", lane: pool.Lane(-1)},
		{name: "past background", lane: pool.Background + 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()

			_, err := r.pool.Call(context.Background(), tt.lane, actionExport)

			require.ErrorIs(t, err, fault.ErrInvalid)
			require.Zero(t, r.opener.opened())
		})
	}
}

func TestMemoryRefusalIsUnavailableMemory(t *testing.T) {
	r := newRig()
	r.opener.err = fmt.Errorf("admit: %w", runtime.ErrMemoryUnavailable)

	_, err := r.pool.Call(context.Background(), pool.User, actionExport)

	require.Equal(t, "memory", reason(t, err))
}

func TestClosedPoolIsUnavailableClosed(t *testing.T) {
	r := newRig()
	require.NoError(t, r.pool.Close(context.Background()))

	_, err := r.pool.Call(context.Background(), pool.User, actionExport)

	require.Equal(t, "closed", reason(t, err))
}
