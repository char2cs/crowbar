package variant

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const checkDeadline = 30 * time.Second

func runThen(
	ctx context.Context,
	session Session,
	checks []scenario.Check,
) error {
	for index, check := range checks {
		if err := runCheck(ctx, session, check); err != nil {
			return fmt.Errorf("then check %d: %w", index+1, err)
		}
	}
	return nil
}

func runCheck(
	ctx context.Context,
	session Session,
	check scenario.Check,
) error {
	switch {
	case check.Get != nil:
		return callAPI(ctx, session, *check.Get)
	case check.CLI != nil:
		return callCLI(ctx, session, *check.CLI)
	case check.File != nil:
		return checkFile(session.Root, *check.File)
	case check.Pane != nil:
		return queryPane(ctx, session, *check.Pane)
	default:
		return waitFor(ctx, session, scenario.WaitFor{Event: check.Stream, Deadline: checkDeadline})
	}
}

func checkFile(
	root string,
	check scenario.FileCheck,
) (
	err error,
) {
	tree, err := os.OpenRoot(root)
	if err != nil {
		return fmt.Errorf("file %q: %w", check.Path, err)
	}
	defer func() { err = errors.Join(err, tree.Close()) }()
	content, err := tree.ReadFile(check.Path)
	if err != nil {
		return fmt.Errorf("file %q: %w", check.Path, err)
	}
	if !strings.Contains(string(content), check.Contains) {
		return fmt.Errorf("file %q: content lacks %q: %w", check.Path, check.Contains, ErrUnexpected)
	}
	return nil
}
