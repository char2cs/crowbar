package touch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func clickTarget(
	ctx context.Context,
	session stage.Session,
	click gesture.Click,
) error {
	if session.Shell.Clicks == nil {
		return fmt.Errorf("click %q: %w", click.Target, desk.ErrNoShell)
	}
	target, err := session.Scope.ExpandText(click.Target)
	if err != nil {
		return fmt.Errorf("click %q: %w", click.Target, err)
	}
	return session.Shell.Clicks.Click(ctx, target, click.Button, click.Count)
}
