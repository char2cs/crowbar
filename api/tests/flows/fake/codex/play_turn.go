package codex

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func compactionSteps() []script.Step {
	return []script.Step{{Kind: script.KindCompact, Action: &script.Compact{}}}
}

func runTurn(
	ctx context.Context,
	t *turn,
	steps []script.Step,
) error {
	if err := t.begin(); err != nil {
		return err
	}
	end, err := endOf(ctx, playSteps(ctx, t, steps))
	if err != nil {
		return err
	}
	return t.finish(end)
}

func endOf(
	ctx context.Context,
	played error,
) (
	end turnEnd,
	err error,
) {
	var ended *turnEnd
	switch {
	case played == nil:
		return turnEnd{Status: statusCompleted}, nil
	case errors.As(played, &ended):
		return *ended, nil
	case errors.Is(context.Cause(ctx), errInterrupted):
		return turnEnd{Status: statusInterrupted}, nil
	}
	return turnEnd{}, played
}

func playSteps(
	ctx context.Context,
	t *turn,
	steps []script.Step,
) error {
	for _, step := range steps {
		if ctx.Err() != nil {
			return fmt.Errorf("play steps: %w", context.Cause(ctx))
		}
		if err := playStep(ctx, t, step); err != nil {
			return err
		}
	}
	return nil
}

func playStep(
	ctx context.Context,
	t *turn,
	step script.Step,
) error {
	play, known := handlerFor(step.Kind)
	if !known {
		return fmt.Errorf("play step %q: %w", string(step.Kind), ErrUnsupportedStep)
	}
	return play(ctx, t, step.Action)
}
