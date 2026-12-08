package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Menus interface {
	Activate(ctx context.Context, path []string) error
}

func activateMenu(
	ctx context.Context,
	session Session,
	menu scenario.StepMenu,
) error {
	if session.Shell.Menus == nil {
		return fmt.Errorf("menu %q: %w", menu.Path, ErrNoShell)
	}
	return session.Shell.Menus.Activate(ctx, menu.Path)
}
