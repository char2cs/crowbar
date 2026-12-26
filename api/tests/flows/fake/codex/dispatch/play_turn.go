package dispatch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
)

func CompactionSteps() []sequence.Step {
	return []sequence.Step{{Kind: contract.KindCompact, Action: &disrupt.Compact{}}}
}

func RunTurn(
	ctx context.Context,
	t *turn.Turn,
	steps []sequence.Step,
) error {
	if err := t.Begin(); err != nil {
		return err
	}
	end, err := turn.EndOf(ctx, t.Env.Play(ctx, t, steps))
	if err != nil {
		return err
	}
	return t.Finish(end)
}

func PlaySteps(
	ctx context.Context,
	t *turn.Turn,
	steps []sequence.Step,
) error {
	for _, step := range steps {
		if ctx.Err() != nil {
			return fmt.Errorf("play steps: %w", context.Cause(ctx))
		}
		if !step.AppliesTo(t.Cue) {
			continue
		}
		if err := playStep(ctx, t, step); err != nil {
			return err
		}
	}
	return nil
}

func playStep(
	ctx context.Context,
	t *turn.Turn,
	step sequence.Step,
) error {
	play, known := HandlerFor(step.Kind)
	if !known {
		return fmt.Errorf("play step %q: %w", string(step.Kind), ErrUnsupportedStep)
	}
	return play(ctx, t, step.Action)
}
