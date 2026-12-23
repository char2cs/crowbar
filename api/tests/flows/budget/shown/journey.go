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
	preparing   = "Preparing…"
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
	_, err = j.await(ctx, "the row of the Space", func(
		elements []observe.Element,
	) bool {
		return slices.ContainsFunc(elements, func(element observe.Element) bool { return element.ID == spacePrefix+space })
	})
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
	before, err := j.app.Snapshots.Snapshot(ctx)
	if err != nil {
		return 0, err
	}
	if err = j.app.Keys.Key(ctx, newThread); err != nil {
		return 0, err
	}
	if err = j.app.Keys.Type(ctx, prompt); err != nil {
		return 0, err
	}
	start := time.Now()
	if err = j.app.Keys.Key(ctx, sendChord); err != nil {
		return 0, err
	}
	drawn, err := j.await(ctx, "the new chat drawn with "+preparing, func(
		elements []observe.Element,
	) bool {
		return saying(elements) > saying(before)
	})
	return drawn.Sub(start), err
}

func saying(
	elements []observe.Element,
) (
	count int,
) {
	for _, element := range elements {
		if strings.Contains(element.Text, preparing) {
			count++
		}
	}
	return count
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
