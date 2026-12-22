package collection_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func TestGathering_Collect(t *testing.T) {
	plan := []collection.Planned{{Extension: "first"}, {Extension: "second"}}
	results := make(chan collection.Settled, len(plan))
	results <- collection.Settled{Index: 1, Contribution: collection.Contribution{Extension: "second", Status: collection.StatusReady}}
	results <- collection.Settled{Index: 0, Dropped: true}
	gathering := collection.NewGathering(plan)

	remaining, err := gathering.Collect(t.Context(), results, nil)

	require.NoError(t, err)
	assert.Zero(t, remaining)
	assert.Equal(t, []collection.Contribution{{Extension: "second", Status: collection.StatusReady}}, gathering.Answered())
}

func cancelledContext(
	t *testing.T,
) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func liveContext(
	t *testing.T,
) context.Context {
	t.Helper()
	return t.Context()
}

func TestGathering_CollectStopsEarly(t *testing.T) {
	spent := make(chan time.Time, 1)
	spent <- time.Time{}
	tests := []struct {
		name    string
		ctx     func(t *testing.T) context.Context
		budget  <-chan time.Time
		wantErr error
	}{
		{name: "budget spent", ctx: liveContext, budget: spent},
		{name: "request cancelled", ctx: cancelledContext, wantErr: context.Canceled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tc.ctx(t)
			gathering := collection.NewGathering([]collection.Planned{{Extension: extension.ID("late")}})

			remaining, err := gathering.Collect(ctx, nil, tc.budget)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, 1, remaining)
			assert.Equal(t, []collection.Contribution{{Extension: "late", Status: collection.StatusPending}}, gathering.Answered())
		})
	}
}
