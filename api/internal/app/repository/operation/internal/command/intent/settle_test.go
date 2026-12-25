package intent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSettleHoldsNewAttemptsOff(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, clock := Seeded(t)
	keeper := intent.New(ops, clock)
	gone, cancel := context.WithCancel(ctx)
	cancel()
	var seen domainoperation.State

	require.NoError(t, keeper.Settle(ctx, LapsedID, func(op domainoperation.Operation) error {
		seen = op.State
		_, err := keeper.BeginAttempt(gone, LapsedID)
		assert.ErrorIs(t, err, context.Canceled)
		assert.ErrorIs(t, keeper.Settle(gone, LapsedID, nil), context.Canceled)
		return nil
	}))
	require.NoError(t, keeper.Settle(ctx, "no-such-operation", nil))
	key, err := keeper.BeginAttempt(ctx, LapsedID)

	require.NoError(t, err)
	assert.Equal(t, domainoperation.Lapsed, seen)
	assert.Equal(t, LapsedID+"/attempt-2", key.String())
}

func TestDuringRunsOnlyForTheCurrentAttempt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, clock := Seeded(t)
	keeper := intent.New(ops, clock)
	_, err := keeper.BeginAttempt(ctx, LapsedID)
	require.NoError(t, err)
	var ran []int
	during := func(attempt int) error {
		return keeper.During(ctx, LapsedID, attempt, func() error {
			ran = append(ran, attempt)
			return nil
		})
	}

	require.ErrorIs(t, during(1), problem.ErrConflict)
	require.NoError(t, during(2))
	assert.Equal(t, []int{2}, ran)
}
