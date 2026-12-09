package variant

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func queryPane(
	ctx context.Context,
	session Session,
	query scenario.PaneQuery,
) error {
	if session.Shell.Panes == nil {
		return fmt.Errorf("pane %q: %w", query.Label, ErrNoShell)
	}
	text, err := session.Shell.Panes.Query(ctx, query.Label)
	if err != nil {
		return fmt.Errorf("pane %q: %w", query.Label, err)
	}
	if !strings.Contains(text, query.Expect) {
		return fmt.Errorf("pane %q: %q lacks %q: %w", query.Label, text, query.Expect, ErrUnexpected)
	}
	return nil
}

func checkPane(
	ctx context.Context,
	session Session,
	check scenario.PaneCheck,
) error {
	if session.Shell.Panes == nil {
		return fmt.Errorf("pane %q: %w", check.Label, ErrNoShell)
	}
	deadline := time.Now().Add(check.Deadline)
	for {
		err := readPane(ctx, session.Shell.Panes, check)
		retry := errors.Is(err, ErrUnexpected) && time.Now().Before(deadline) && ctx.Err() == nil
		if !retry {
			return err
		}
	}
}

func readPane(
	ctx context.Context,
	panes Panes,
	check scenario.PaneCheck,
) error {
	text, err := panes.Eval(ctx, check.Label, check.Script)
	if err != nil {
		return fmt.Errorf("pane %q: %w", check.Label, err)
	}
	root, err := decode([]byte(text))
	if err != nil {
		return fmt.Errorf("pane %q: %w", check.Label, err)
	}
	if err = expectFields(root, check.Expect); err != nil {
		return fmt.Errorf("pane %q: %w", check.Label, err)
	}
	return nil
}
