package look

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

const shellPoll = 50 * time.Millisecond

func CheckShell(
	ctx context.Context,
	session stage.Session,
	check gesture.ShellCheck,
) error {
	deadline := time.Now().Add(check.Deadline)
	ticker := time.NewTicker(shellPoll)
	defer ticker.Stop()
	for {
		err := checkShellOnce(ctx, session, check)
		if !retryable(err, deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("shell element %q: %w", check.ID, errors.Join(ctx.Err(), err))
		case <-ticker.C:
		}
	}
}

func retryable(
	err error,
	deadline time.Time,
) bool {
	return errors.Is(err, ledger.ErrUnexpected) && time.Now().Before(deadline)
}

func checkShellOnce(
	ctx context.Context,
	session stage.Session,
	check gesture.ShellCheck,
) error {
	if session.Shell.Snapshots == nil {
		return fmt.Errorf("shell element %q: %w", check.ID, desk.ErrNoShell)
	}
	id, err := session.Scope.ExpandText(check.ID)
	if err != nil {
		return fmt.Errorf("shell element %q: %w", check.ID, err)
	}
	text, err := session.Scope.ExpandText(check.Text)
	if err != nil {
		return fmt.Errorf("shell element %q: %w", id, err)
	}
	elements, err := session.Shell.Snapshots.Snapshot(ctx)
	if err != nil {
		return fmt.Errorf("shell element %q: %w", id, err)
	}
	found := slices.IndexFunc(elements, func(element observe.Element) bool { return element.ID == id })
	if found < 0 {
		return expectAbsent(id, check)
	}
	if err = expectCount(elements, id, check); err != nil {
		return err
	}
	return expectElement(elements[found], text, check)
}

func expectCount(
	elements []observe.Element,
	id string,
	check gesture.ShellCheck,
) error {
	if check.Count == 0 {
		return nil
	}
	listed := 0
	for _, element := range elements {
		if element.ID == id {
			listed++
		}
	}
	if listed != check.Count {
		return fmt.Errorf("shell element %q: listed %d times, want %d: %w", id, listed, check.Count, ledger.ErrUnexpected)
	}
	return nil
}

func expectAbsent(
	id string,
	check gesture.ShellCheck,
) error {
	if check.Expected() {
		return fmt.Errorf("shell element %q: not in the snapshot: %w", id, ledger.ErrUnexpected)
	}
	return nil
}

func expectElement(
	element observe.Element,
	text string,
	check gesture.ShellCheck,
) error {
	if !check.Expected() {
		return fmt.Errorf("shell element %q: present: %w", element.ID, ledger.ErrUnexpected)
	}
	if !strings.Contains(element.Text, text) {
		return fmt.Errorf("shell element %q: text %q lacks %q: %w", element.ID, element.Text, text, ledger.ErrUnexpected)
	}
	if check.State != "" && !slices.Contains(element.States, check.State) {
		return fmt.Errorf("shell element %q: states %v lack %q: %w", element.ID, element.States, check.State, ledger.ErrUnexpected)
	}
	return nil
}
