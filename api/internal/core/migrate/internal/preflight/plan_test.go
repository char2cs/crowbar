package preflight

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

type planned struct {
	plan   change.Plan
	err    error
	cancel context.CancelFunc
}

func (p planned) Plan(
	ctx context.Context,
	_ step.Env,
) (
	change.Plan,
	error,
) {
	if p.cancel != nil {
		p.cancel()
		return change.Plan{}, ctx.Err()
	}
	return p.plan, p.err
}

func stepPlanning(
	number int,
	p planned,
) step.Step {
	return step.Step{Number: number, Name: "s", Phase: step.PreOpen, Plan: p.Plan}
}

func TestPlans_ReturnsEachStepsPlanInOrder(t *testing.T) {
	first := change.Plan{RewritesState: true}
	pending := []step.Step{
		stepPlanning(1, planned{plan: first}),
		stepPlanning(2, planned{}),
	}

	got, err := Plans(context.Background(), step.Env{}, pending, outcome.Of(nil))

	require.NoError(t, err)
	assert.Equal(t, []change.Plan{first, {}}, got)
}

func TestPlans_AFailingPlanIsAFaultOfThatStep(t *testing.T) {
	boom := errors.New("boom")
	pending := []step.Step{stepPlanning(3, planned{err: boom})}

	_, err := Plans(context.Background(), step.Env{}, pending, outcome.Of(nil))

	var fault *halt.Fault
	require.ErrorAs(t, err, &fault)
	assert.Equal(t, halt.PlanFailed, fault.Reason)
	assert.Equal(t, 3, fault.Step.Number)
	assert.ErrorIs(t, err, boom)
}

func TestPlans_ACancelledContextIsNotAFault(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pending := []step.Step{stepPlanning(1, planned{cancel: cancel})}

	_, err := Plans(ctx, step.Env{}, pending, outcome.Of(nil))

	require.ErrorIs(t, err, context.Canceled)
	var fault *halt.Fault
	assert.False(t, errors.As(err, &fault))
}
