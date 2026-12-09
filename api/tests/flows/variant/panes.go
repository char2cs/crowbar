package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Panes interface {
	Query(ctx context.Context, label string) (string, error)
	Eval(ctx context.Context, label string, script string) (string, error)
}

func evalPane(
	ctx context.Context,
	session Session,
	eval scenario.PaneEval,
) error {
	if session.Shell.Panes == nil {
		return fmt.Errorf("pane %q: %w", eval.Label, ErrNoShell)
	}
	_, err := session.Shell.Panes.Eval(ctx, eval.Label, eval.Script)
	return err
}
