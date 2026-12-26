package shown

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const (
	sends       = 20
	stepTimeout = 30 * time.Second
	spacePrefix = "space:"
	newThread   = "mod+n"
	sendChord   = "mod+enter"
	dialogID    = "modal"
	dialog      = "new-thread"
	screenID    = "screen"
	workbench   = "workbench"
	panePrefix  = "pane:"
	toastPrefix = "toast:"
	promptFmt   = "shown %02d"
)

type journey struct {
	app desk.Shell
}

func (j journey) sends(
	ctx context.Context,
	space string,
) (
	samples limit.Samples,
	err error,
) {
	_, err = j.await(ctx, "the workbench with the row of the Space", ready(space))
	if err != nil {
		return nil, err
	}
	for index := range sends {
		elapsed, sendErr := j.send(ctx, fmt.Sprintf(promptFmt, index))
		if sendErr != nil {
			return samples, sendErr
		}
		samples = append(samples, elapsed)
	}
	return samples, nil
}

func (j journey) send(
	ctx context.Context,
	prompt string,
) (
	elapsed time.Duration,
	err error,
) {
	if err = j.openDialog(ctx); err != nil {
		return 0, err
	}
	if err = j.app.Keys.Type(ctx, prompt); err != nil {
		return 0, err
	}
	return j.accepted(ctx, paneOf(prompt))
}

func (j journey) accepted(
	ctx context.Context,
	drawn func([]observe.Element) bool,
) (
	elapsed time.Duration,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	for ctx.Err() == nil {
		before, err := j.app.Snapshots.Snapshot(ctx)
		if err != nil {
			return 0, fmt.Errorf("await the pane of the new chat: %w", err)
		}
		start := time.Now()
		if err = j.app.Keys.Key(ctx, sendChord); err != nil {
			return 0, err
		}
		refused := false
		at, err := j.await(ctx, "the pane of the new chat", func(
			elements []observe.Element,
		) bool {
			refused = toasts(elements) > toasts(before)
			return refused || drawn(elements)
		})
		if err != nil || !refused {
			return at.Sub(start), err
		}
	}
	return 0, fmt.Errorf("await the pane of the new chat: %w", context.Cause(ctx))
}

func (j journey) openDialog(
	ctx context.Context,
) error {
	_, err := j.await(ctx, "no dialog", func(
		elements []observe.Element,
	) bool {
		return !shows(elements)
	})
	if err != nil {
		return err
	}
	if err = j.app.Keys.Key(ctx, newThread); err != nil {
		return err
	}
	_, err = j.await(ctx, "the new-thread dialog", shows)
	return err
}

func ready(
	space string,
) func([]observe.Element) bool {
	return func(elements []observe.Element) bool {
		uncovered := slices.ContainsFunc(elements, func(element observe.Element) bool {
			return element.ID == screenID && element.Text == workbench
		})
		return uncovered && slices.ContainsFunc(elements, func(element observe.Element) bool {
			return element.ID == spacePrefix+space
		})
	}
}

func shows(
	elements []observe.Element,
) bool {
	return slices.ContainsFunc(elements, func(element observe.Element) bool {
		return element.ID == dialogID && element.Text == dialog
	})
}

func toasts(
	elements []observe.Element,
) (
	count int,
) {
	for _, element := range elements {
		if strings.HasPrefix(element.ID, toastPrefix) {
			count++
		}
	}
	return count
}

func paneOf(
	prompt string,
) func([]observe.Element) bool {
	return func(elements []observe.Element) bool {
		return slices.ContainsFunc(elements, func(element observe.Element) bool {
			return strings.HasPrefix(element.ID, panePrefix) && strings.Contains(element.Text, prompt)
		})
	}
}

func (j journey) await(
	ctx context.Context,
	what string,
	seen func([]observe.Element) bool,
) (
	at time.Time,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	for ctx.Err() == nil {
		elements, snapshotErr := j.app.Snapshots.Snapshot(ctx)
		if snapshotErr != nil {
			return time.Time{}, fmt.Errorf("await %s: %w", what, snapshotErr)
		}
		if seen(elements) {
			return time.Now(), nil
		}
	}
	return time.Time{}, fmt.Errorf("await %s: %w", what, context.Cause(ctx))
}
