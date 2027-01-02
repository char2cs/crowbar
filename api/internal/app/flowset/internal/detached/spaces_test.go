package detached_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/detached"
)

func deleteSpace(
	ctx context.Context,
	flow *steppedFlow,
	finisher detached.Finisher,
) error {
	return detached.NewSpaces(flow, finisher).Delete(ctx, "space")
}

func TestRegression_Spaces_DeleteGoesOnAtEveryStepItsRequestEndsAt(t *testing.T) {
	requireGoesOnAtEveryStep(t, deleteSpace)
}
