package variant

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Snapshots interface {
	Snapshot(ctx context.Context) ([]Element, error)
}

const shellPoll = 50 * time.Millisecond

func checkShell(
	ctx context.Context,
	session Session,
	check scenario.ShellCheck,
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
	return errors.Is(err, ErrUnexpected) && time.Now().Before(deadline)
}

func checkShellOnce(
	ctx context.Context,
	session Session,
	check scenario.ShellCheck,
) error {
	if session.Shell.Snapshots == nil {
		return fmt.Errorf("shell element %q: %w", check.ID, ErrNoShell)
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
	found := slices.IndexFunc(elements, func(element Element) bool { return element.ID == id })
	if found < 0 {
		return expectAbsent(id, check)
	}
	return expectElement(elements[found], text, check)
}

func expectAbsent(
	id string,
	check scenario.ShellCheck,
) error {
	if check.Expected() {
		return fmt.Errorf("shell element %q: not in the snapshot: %w", id, ErrUnexpected)
	}
	return nil
}

func expectElement(
	element Element,
	text string,
	check scenario.ShellCheck,
) error {
	if !check.Expected() {
		return fmt.Errorf("shell element %q: present: %w", element.ID, ErrUnexpected)
	}
	if !strings.Contains(element.Text, text) {
		return fmt.Errorf("shell element %q: text %q lacks %q: %w", element.ID, element.Text, text, ErrUnexpected)
	}
	if check.State != "" && !slices.Contains(element.States, check.State) {
		return fmt.Errorf("shell element %q: states %v lack %q: %w", element.ID, element.States, check.State, ErrUnexpected)
	}
	return nil
}
