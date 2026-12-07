package variant

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const halves = 2

func runWhen(
	ctx context.Context,
	session Session,
	steps []scenario.Step,
	between Hook,
) error {
	middle := len(steps) / halves
	if err := runSteps(ctx, session, steps[:middle], 0); err != nil {
		return err
	}
	if err := between(ctx); err != nil {
		return err
	}
	return runSteps(ctx, session, steps[middle:], middle)
}

func runSteps(
	ctx context.Context,
	session Session,
	steps []scenario.Step,
	done int,
) error {
	for index, step := range steps {
		if err := runStep(ctx, session, step); err != nil {
			return fmt.Errorf("when step %d: %w", done+index+1, err)
		}
	}
	return nil
}

func runStep(
	ctx context.Context,
	session Session,
	step scenario.Step,
) error {
	switch {
	case step.Post != nil:
		return callAPI(ctx, session, *step.Post)
	case step.Get != nil:
		return callAPI(ctx, session, *step.Get)
	case step.CLI != nil:
		return callCLI(ctx, session, *step.CLI)
	case step.WaitFor != nil:
		return waitFor(ctx, session, *step.WaitFor)
	case step.ClockAdvance != nil:
		return advanceClock(ctx, session, *step.ClockAdvance)
	case step.Fault != nil:
		return session.Faults.Inject(ctx, *step.Fault)
	case step.PaneEval != nil:
		return evalPane(ctx, session, *step.PaneEval)
	case step.PaneQuery != nil:
		return queryPane(ctx, session, *step.PaneQuery)
	case step.Key != "":
		return pressKey(ctx, session, step.Key)
	default:
		return typeText(ctx, session, step.Type)
	}
}

func waitFor(
	ctx context.Context,
	session Session,
	wait scenario.WaitFor,
) error {
	if _, err := session.Link.ReadUntil(ctx, wait.Event, time.Now().Add(wait.Deadline)); err != nil {
		return fmt.Errorf("wait for %q: %w", wait.Event, err)
	}
	return nil
}
