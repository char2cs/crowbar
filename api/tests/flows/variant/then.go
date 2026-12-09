package variant

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
		return callAPI(ctx, session, destination{}, *check.Get)
	case check.CLI != nil:
		return callCLI(ctx, session, destination{}, *check.CLI)
	case check.File != nil:
		return checkFile(session, *check.File)
	case check.Pane != nil:
		return queryPane(ctx, session, *check.Pane)
	case check.PaneAt != nil:
		return checkPane(ctx, session, *check.PaneAt)
	case check.Shell != nil:
		return checkShell(ctx, session, *check.Shell)
	default:
		return waitFor(ctx, session, scenario.WaitFor{Event: check.Stream, Deadline: checkDeadline})
	}
}

func checkFile(
	session Session,
	check scenario.FileCheck,
) error {
	path, err := session.Scope.ExpandText(check.Path)
	if err != nil {
		return fmt.Errorf("file %q: %w", check.Path, err)
	}
	contains, err := session.Scope.ExpandText(check.Contains)
	if err != nil {
		return fmt.Errorf("file %q: %w", path, err)
	}
	content, err := readUnder(session.Root, path)
	if err != nil {
		return fmt.Errorf("file %q: %w", path, err)
	}
	if !strings.Contains(content, contains) {
		return fmt.Errorf("file %q: content lacks %q: %w", path, contains, ErrUnexpected)
	}
	return nil
}

func readUnder(
	root string,
	path string,
) (
	content string,
	err error,
) {
	if filepath.IsAbs(path) {
		root, path = filepath.Dir(path), filepath.Base(path)
	}
	tree, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, tree.Close()) }()
	body, err := tree.ReadFile(path)
	return string(body), err
}
