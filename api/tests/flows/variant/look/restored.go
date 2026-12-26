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
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const (
	restoreDeadline = 30 * time.Second
	idModal         = "modal"
	idPopover       = "popover"
	prefixPane      = "pane:"
	prefixPaneKind  = "pane-kind:"
	kindChat        = "core.chat"
	composerLabel   = "Message the agent"
	noElements      = "[]"
)

var (
	ErrNotRestored  = errors.New("variant: the shell did not bring its panes and composers back")
	ErrStillCovered = errors.New("variant: a dialog or popover stayed open after the last step")
)

func RestartIfUncovered(
	ctx context.Context,
	shell desk.Shell,
) (
	restarted bool,
	err error,
) {
	shown, err := shownElements(ctx, shell.Snapshots)
	if err != nil || covered(shown) {
		return false, err
	}
	if err = shell.Restarter.Restart(ctx); err != nil {
		return false, fmt.Errorf("restart shell: %w", err)
	}
	if err = awaitRestored(ctx, shell.Snapshots, panesOf(shown)); err != nil {
		return true, err
	}
	if !holdsChat(shown) || shell.Panes == nil {
		return true, nil
	}
	return true, awaitComposer(ctx, shell.Panes)
}

func RestartOnceUncovered(
	ctx context.Context,
	shell desk.Shell,
) error {
	deadline := time.NewTimer(restoreDeadline)
	defer deadline.Stop()
	ticker := time.NewTicker(shellPoll)
	defer ticker.Stop()
	for {
		restarted, err := RestartIfUncovered(ctx, shell)
		if restarted || err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("restart shell: %w: %w", ErrStillCovered, ctx.Err())
		case <-deadline.C:
			return fmt.Errorf("restart shell: %w", ErrStillCovered)
		case <-ticker.C:
		}
	}
}

func holdsChat(
	shown []observe.Element,
) bool {
	return slices.ContainsFunc(shown, func(element observe.Element) bool {
		return strings.HasPrefix(element.ID, prefixPaneKind) && element.Text == kindChat
	})
}

func awaitComposer(
	ctx context.Context,
	panes observe.Panes,
) error {
	deadline := time.NewTimer(restoreDeadline)
	defer deadline.Stop()
	ticker := time.NewTicker(shellPoll)
	defer ticker.Stop()
	for {
		found, err := panes.Query(ctx, composerLabel)
		if err == nil && found != noElements {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("restart shell: waiting for the composer: %w", errors.Join(ctx.Err(), err))
		case <-deadline.C:
			return fmt.Errorf("restart shell: the composer is not back: %w", errors.Join(ErrNotRestored, err))
		case <-ticker.C:
		}
	}
}

func shownElements(
	ctx context.Context,
	snapshots observe.Snapshots,
) (
	shown []observe.Element,
	err error,
) {
	if snapshots == nil {
		return nil, nil
	}
	shown, err = snapshots.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("restart shell: snapshot before: %w", err)
	}
	return shown, nil
}

func covered(
	shown []observe.Element,
) bool {
	return slices.ContainsFunc(shown, func(element observe.Element) bool {
		return element.ID == idModal || element.ID == idPopover
	})
}

func panesOf(
	shown []observe.Element,
) []observe.Element {
	return slices.DeleteFunc(slices.Clone(shown), func(element observe.Element) bool {
		return !strings.HasPrefix(element.ID, prefixPane)
	})
}

func awaitRestored(
	ctx context.Context,
	snapshots observe.Snapshots,
	held []observe.Element,
) error {
	if len(held) == 0 {
		return nil
	}
	deadline := time.NewTimer(restoreDeadline)
	defer deadline.Stop()
	ticker := time.NewTicker(shellPoll)
	defer ticker.Stop()
	for {
		missing, err := missingFrom(ctx, snapshots, held)
		if err != nil || missing == "" {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("restart shell: waiting for %q: %w", missing, ctx.Err())
		case <-deadline.C:
			return fmt.Errorf("restart shell: %q not back: %w", missing, ErrNotRestored)
		case <-ticker.C:
		}
	}
}

func missingFrom(
	ctx context.Context,
	snapshots observe.Snapshots,
	held []observe.Element,
) (
	missing string,
	err error,
) {
	elements, err := snapshots.Snapshot(ctx)
	if err != nil {
		return "", fmt.Errorf("restart shell: snapshot after: %w", err)
	}
	for _, want := range held {
		if !backIn(elements, want) {
			return want.ID, nil
		}
	}
	return "", nil
}

func backIn(
	elements []observe.Element,
	want observe.Element,
) bool {
	return slices.ContainsFunc(elements, func(element observe.Element) bool {
		return element.ID == want.ID && stillShown(element, want)
	})
}

func stillShown(
	element observe.Element,
	want observe.Element,
) bool {
	if !slices.Contains(want.States, gesture.StateSelected) {
		return true
	}
	return slices.Contains(element.States, gesture.StateSelected)
}
