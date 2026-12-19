package check

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
)

func stepPlanning(
	number int,
	plan func(context.Context, step.Env) (change.Plan, error),
) step.Step {
	return step.Step{Number: number, Name: "s", Phase: step.PreOpen, Plan: plan}
}

func TestPlans_ReturnsEachStepsPlanInOrder(t *testing.T) {
	first := change.Plan{RewritesState: true}
	pending := []step.Step{
		stepPlanning(1, func(context.Context, step.Env) (change.Plan, error) { return first, nil }),
		stepPlanning(2, func(context.Context, step.Env) (change.Plan, error) { return change.Plan{}, nil }),
	}

	got, err := Plans(context.Background(), step.Env{}, pending, view.Of(nil))

	require.NoError(t, err)
	assert.Equal(t, []change.Plan{first, {}}, got)
}

func TestPlans_AFailingPlanIsAFaultOfThatStep(t *testing.T) {
	boom := errors.New("boom")
	pending := []step.Step{stepPlanning(3, func(context.Context, step.Env) (change.Plan, error) { return change.Plan{}, boom })}

	_, err := Plans(context.Background(), step.Env{}, pending, view.Of(nil))

	var fault *halt.Fault
	require.ErrorAs(t, err, &fault)
	assert.Equal(t, halt.PlanFailed, fault.Reason)
	assert.Equal(t, 3, fault.Step.Number)
	assert.ErrorIs(t, err, boom)
}

func TestPlans_ACancelledContextIsNotAFault(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pending := []step.Step{stepPlanning(1, func(ctx context.Context, _ step.Env) (change.Plan, error) {
		cancel()
		return change.Plan{}, ctx.Err()
	})}

	_, err := Plans(ctx, step.Env{}, pending, view.Of(nil))

	require.ErrorIs(t, err, context.Canceled)
	var fault *halt.Fault
	assert.False(t, errors.As(err, &fault))
}
