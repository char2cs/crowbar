package touch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func dragTarget(
	ctx context.Context,
	session stage.Session,
	drag gesture.StepDrag,
) error {
	if session.Shell.Drags == nil {
		return fmt.Errorf("drag %q to %q: %w", drag.From, drag.To, desk.ErrNoShell)
	}
	from, err := session.Scope.ExpandText(drag.From)
	if err != nil {
		return fmt.Errorf("drag %q to %q: %w", drag.From, drag.To, err)
	}
	to, err := session.Scope.ExpandText(drag.To)
	if err != nil {
		return fmt.Errorf("drag %q to %q: %w", drag.From, drag.To, err)
	}
	return session.Shell.Drags.Drag(ctx, from, to)
}
