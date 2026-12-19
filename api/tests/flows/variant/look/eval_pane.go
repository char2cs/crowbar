package look

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func EvalPane(
	ctx context.Context,
	session stage.Session,
	eval inspect.PaneEval,
) error {
	if session.Shell.Panes == nil {
		return fmt.Errorf("pane %q: %w", eval.Label, desk.ErrNoShell)
	}
	_, err := session.Shell.Panes.Eval(ctx, eval.Label, eval.Script)
	return err
}
