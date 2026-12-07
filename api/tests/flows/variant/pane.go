package variant

import (
	"context"
	"fmt"
	"strings"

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
