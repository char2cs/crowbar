package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Drags interface {
	Drag(ctx context.Context, from string, to string) error
}

func dragTarget(
	ctx context.Context,
	session Session,
	drag scenario.StepDrag,
) error {
	if session.Shell.Drags == nil {
		return fmt.Errorf("drag %q to %q: %w", drag.From, drag.To, ErrNoShell)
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
