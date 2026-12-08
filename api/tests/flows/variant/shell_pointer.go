package variant

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func isPointerStep(
	step scenario.Step,
) bool {
	return step.Click != nil || step.RightClick != "" || step.Drag != nil || step.Menu != nil
}

func runPointerStep(
	ctx context.Context,
	session Session,
	step scenario.Step,
) error {
	switch {
	case step.Click != nil:
		return clickTarget(ctx, session, *step.Click)
	case step.RightClick != "":
		return clickTarget(ctx, session, scenario.Click{Target: step.RightClick, Button: scenario.ButtonRight})
	case step.Drag != nil:
		return dragTarget(ctx, session, *step.Drag)
	default:
		return activateMenu(ctx, session, *step.Menu)
	}
}
