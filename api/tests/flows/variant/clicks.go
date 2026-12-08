package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Clicks interface {
	Click(ctx context.Context, target string, button string, count int) error
}

func clickTarget(
	ctx context.Context,
	session Session,
	click scenario.Click,
) error {
	if session.Shell.Clicks == nil {
		return fmt.Errorf("click %q: %w", click.Target, ErrNoShell)
	}
	target, err := session.Scope.ExpandText(click.Target)
	if err != nil {
		return fmt.Errorf("click %q: %w", click.Target, err)
	}
	return session.Shell.Clicks.Click(ctx, target, click.Button, click.Count)
}
