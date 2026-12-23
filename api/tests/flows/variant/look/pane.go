package look

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func QueryPane(
	ctx context.Context,
	session stage.Session,
	query inspect.PaneQuery,
) error {
	if session.Shell.Panes == nil {
		return fmt.Errorf("pane %q: %w", query.Label, desk.ErrNoShell)
	}
	text, err := session.Shell.Panes.Query(ctx, query.Label)
	if err != nil {
		return fmt.Errorf("pane %q: %w", query.Label, err)
	}
	if !strings.Contains(text, query.Expect) {
		return fmt.Errorf("pane %q: %q lacks %q: %w", query.Label, text, query.Expect, ledger.ErrUnexpected)
	}
	return nil
}

func CheckPane(
	ctx context.Context,
	session stage.Session,
	check inspect.PaneCheck,
) error {
	if session.Shell.Panes == nil {
		return fmt.Errorf("pane %q: %w", check.Label, desk.ErrNoShell)
	}
	deadline := time.Now().Add(check.Deadline)
	for {
		err := readPane(ctx, session.Shell.Panes, check)
		unmet := errors.Is(err, ledger.ErrUnexpected) || errors.Is(err, observe.ErrNoPane)
		waiting := unmet && time.Now().Before(deadline) && ctx.Err() == nil
		if !waiting {
			return err
		}
	}
}

func readPane(
	ctx context.Context,
	panes observe.Panes,
	check inspect.PaneCheck,
) error {
	text, err := panes.Eval(ctx, check.Label, check.Script)
	if err != nil {
		return fmt.Errorf("pane %q: %w", check.Label, err)
	}
	root, err := ledger.Decode([]byte(text))
	if err != nil {
		return fmt.Errorf("pane %q: %w", check.Label, err)
	}
	if err = ledger.ExpectFields(root, check.Expect); err != nil {
		return fmt.Errorf("pane %q: %w", check.Label, err)
	}
	return nil
}
