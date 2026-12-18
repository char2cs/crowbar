package touch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func activateMenu(
	ctx context.Context,
	session stage.Session,
	menu gesture.StepMenu,
) error {
	if session.Shell.Menus == nil {
		return fmt.Errorf("menu %q: %w", menu.Path, desk.ErrNoShell)
	}
	return session.Shell.Menus.Activate(ctx, menu.Path)
}
