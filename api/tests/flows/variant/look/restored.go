package look

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const (
	restoreDeadline = 30 * time.Second
	idModal         = "modal"
	prefixPane      = "pane:"
	prefixField     = "modal-field:"
)

var ErrNotRestored = errors.New("variant: the shell did not bring its panes and drafts back")

func RestoredAfter(
	ctx context.Context,
	snapshots observe.Snapshots,
	restart func(ctx context.Context) error,
) error {
	held, err := heldBeforeRestart(ctx, snapshots)
	if err != nil {
		return err
	}
	if err = restart(ctx); err != nil {
		return fmt.Errorf("restart shell: %w", err)
	}
	return awaitRestored(ctx, snapshots, held)
}

func heldBeforeRestart(
	ctx context.Context,
	snapshots observe.Snapshots,
) (
	held []observe.Element,
	err error,
) {
	if snapshots == nil {
		return nil, nil
	}
	elements, err := snapshots.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("restart shell: snapshot before: %w", err)
	}
	return slices.DeleteFunc(slices.Clone(elements), func(element observe.Element) bool { return !restorable(element) }), nil
}

func restorable(
	element observe.Element,
) bool {
	return element.ID == idModal || strings.HasPrefix(element.ID, prefixPane) || strings.HasPrefix(element.ID, prefixField)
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
		return element.ID == want.ID && sameDraft(element, want) && stillShown(element, want)
	})
}

func sameDraft(
	element observe.Element,
	want observe.Element,
) bool {
	return !strings.HasPrefix(want.ID, prefixField) || element.Text == want.Text
}

func stillShown(
	element observe.Element,
	want observe.Element,
) bool {
	if !strings.HasPrefix(want.ID, prefixPane) || !slices.Contains(want.States, gesture.StateSelected) {
		return true
	}
	return slices.Contains(element.States, gesture.StateSelected)
}
