package detached_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/detached"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

type heldFlow struct {
	*steppedFlow
}

func (f heldFlow) Run(
	ctx context.Context,
) error {
	return f.walk(ctx)
}

func (f heldFlow) Resume(
	ctx context.Context,
) error {
	return f.walk(ctx)
}

func (f heldFlow) Hold(
	ctx context.Context,
	_ call.HoldRequest,
) error {
	return f.walk(ctx)
}

func holdRemoval(
	ctx context.Context,
	flow *steppedFlow,
	finisher detached.Finisher,
) error {
	return detached.NewHolds(heldFlow{flow}, finisher).Hold(ctx, call.HoldRequest{})
}

func TestRegression_Holds_GoOnAtEveryStepTheirRequestEndsAt(t *testing.T) {
	requireGoesOnAtEveryStep(t, holdRemoval)
}
