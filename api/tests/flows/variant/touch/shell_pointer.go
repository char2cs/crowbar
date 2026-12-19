package touch

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func IsPointerStep(
	step script.Step,
) bool {
	return step.Click != nil || step.RightClick != "" || step.Drag != nil || step.Menu != nil
}

func RunPointerStep(
	ctx context.Context,
	session stage.Session,
	step script.Step,
) error {
	switch {
	case step.Click != nil:
		return clickTarget(ctx, session, *step.Click)
	case step.RightClick != "":
		return clickTarget(ctx, session, gesture.Click{Target: step.RightClick, Button: gesture.ButtonRight})
	case step.Drag != nil:
		return dragTarget(ctx, session, *step.Drag)
	default:
		return activateMenu(ctx, session, *step.Menu)
	}
}
