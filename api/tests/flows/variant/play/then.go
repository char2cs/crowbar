package play

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/look"
	"github.com/char2cs/crowbar/api/tests/flows/variant/request"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

const checkDeadline = 30 * time.Second

func runThen(
	ctx context.Context,
	session stage.Session,
	checks []script.Check,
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
	session stage.Session,
	check script.Check,
) error {
	switch {
	case check.Get != nil:
		return request.CallAPI(ctx, session, request.Destination{Host: check.Host}, *check.Get)
	case check.CLI != nil:
		return request.CallCLI(ctx, session, request.Destination{Host: check.Host}, *check.CLI)
	case check.WaitFor != nil:
		return waitFor(ctx, session, *check.WaitFor)
	case check.File != nil:
		return checkFile(session, *check.File)
	case check.Pane != nil:
		return look.QueryPane(ctx, session, *check.Pane)
	case check.PaneAt != nil:
		return look.CheckPane(ctx, session, *check.PaneAt)
	case check.Shell != nil:
		return look.CheckShell(ctx, session, *check.Shell)
	default:
		return waitFor(ctx, session, invoke.WaitFor{Event: check.Stream, Deadline: checkDeadline})
	}
}

func checkFile(
	session stage.Session,
	check invoke.FileCheck,
) error {
	path, err := session.Scope.ExpandText(check.Path)
	if err != nil {
		return fmt.Errorf("file %q: %w", check.Path, err)
	}
	contains, err := session.Scope.ExpandReported(check.Contains)
	if err != nil {
		return fmt.Errorf("file %q: %w", path, err)
	}
	if check.Absent {
		return checkAbsent(session.Root, path)
	}
	content, err := readUnder(session.Root, path)
	if err != nil {
		return fmt.Errorf("file %q: %w", path, err)
	}
	if !strings.Contains(content, contains) {
		return fmt.Errorf("file %q: content lacks %q: %w", path, contains, ledger.ErrUnexpected)
	}
	return nil
}

func checkAbsent(
	root string,
	path string,
) error {
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("file %q: %w", path, err)
	}
	return fmt.Errorf("file %q is still there: %w", path, ledger.ErrUnexpected)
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
