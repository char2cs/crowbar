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
	treatment Treatment,
) error {
	middle := len(steps) / halves
	if err := runSteps(ctx, session, steps[:middle], 0, treatment.After); err != nil {
		return err
	}
	if err := treatment.Between(ctx); err != nil {
		return err
	}
	return runSteps(ctx, session, steps[middle:], middle, treatment.After)
}

func runSteps(
	ctx context.Context,
	session Session,
	steps []scenario.Step,
	done int,
	after StepHook,
) error {
	for index, step := range steps {
		if err := runStep(ctx, session, step); err != nil {
			return fmt.Errorf("when step %d: %w", done+index+1, err)
		}
		if err := after(ctx, step.ID); err != nil {
			return fmt.Errorf("when step %d: after %q: %w", done+index+1, step.ID, err)
		}
	}
	return nil
}

func runStep(
	ctx context.Context,
	session Session,
	step scenario.Step,
) error {
	to := destination{host: step.Host, capture: step.Capture}
	switch {
	case step.Post != nil:
		return callAPI(ctx, session, to, *step.Post)
	case step.Get != nil:
		return callAPI(ctx, session, to, *step.Get)
	case step.CLI != nil:
		return callCLI(ctx, session, to, *step.CLI)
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
	case step.Click != nil:
		return clickTarget(ctx, session, *step.Click)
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
