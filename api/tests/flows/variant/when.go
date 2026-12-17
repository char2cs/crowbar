package variant

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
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
	if err := runSteps(ctx, session, steps[:middle], 0, treatment); err != nil {
		return err
	}
	if err := treatment.Between(ctx); err != nil {
		return err
	}
	return runSteps(ctx, session, steps[middle:], middle, treatment)
}

func runSteps(
	ctx context.Context,
	session Session,
	steps []scenario.Step,
	done int,
	treatment Treatment,
) error {
	for index, step := range steps {
		if err := runOrRefuse(ctx, session, step, treatment.Refused); err != nil {
			return fmt.Errorf("when step %d: %w", done+index+1, err)
		}
		if err := treatment.After(ctx, step.ID); err != nil {
			return fmt.Errorf("when step %d: after %q: %w", done+index+1, step.ID, err)
		}
	}
	return nil
}

func runOrRefuse(
	ctx context.Context,
	session Session,
	step scenario.Step,
	refused Refusal,
) error {
	call := callOf(step)
	if call == nil || !refused(*call) {
		return runStep(ctx, session, step)
	}
	return refuseStep(ctx, session, step)
}

func runStep(
	ctx context.Context,
	session Session,
	step scenario.Step,
) error {
	to := destination{host: step.Host, as: step.As, capture: step.Capture}
	switch {
	case step.Post != nil:
		return callAPI(ctx, session, to, *step.Post)
	case step.Get != nil:
		return callAPI(ctx, session, to, *step.Get)
	case step.GetUntil != nil:
		return callAPIUntil(ctx, session, to, *step.GetUntil)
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
	case step.PaneCheck != nil:
		return checkPane(ctx, session, *step.PaneCheck)
	case step.PaneQuery != nil:
		return queryPane(ctx, session, *step.PaneQuery)
	case step.ShellWait != nil:
		return checkShell(ctx, session, step.ShellWait.ShellCheck)
	case step.Paste != nil:
		return pasteClipboard(ctx, session, *step.Paste)
	case isPointerStep(step):
		return runPointerStep(ctx, session, step)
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
	deadline := time.Now().Add(wait.Deadline)
	match, err := session.Scope.ExpandMap(wait.Match)
	if err != nil {
		return fmt.Errorf("wait for %q: %w", wait.Event, err)
	}
	if err = subscribeTo(session, wait.Scope); err != nil {
		return fmt.Errorf("wait for %q: %w", wait.Event, err)
	}
	if wait.Until != "" {
		return waitExactly(ctx, session, wait, match, deadline)
	}
	for time.Now().Before(deadline) {
		frame, readErr := session.Link.ReadUntil(ctx, wait.Event, deadline)
		if readErr != nil {
			return fmt.Errorf("wait for %q: %w", wait.Event, readErr)
		}
		held, matchErr := frameHolds(frame, match)
		if matchErr != nil {
			return fmt.Errorf("wait for %q: %w", wait.Event, matchErr)
		}
		if held {
			return nil
		}
	}
	return fmt.Errorf("wait for %q: %w", wait.Event, client.ErrEventNotSeen)
}

func waitExactly(
	ctx context.Context,
	session Session,
	wait scenario.WaitFor,
	match map[string]any,
	deadline time.Time,
) error {
	untilMatch, err := session.Scope.ExpandMap(wait.UntilMatch)
	if err != nil {
		return fmt.Errorf("wait for %q until %q: %w", wait.Event, wait.Until, err)
	}
	want := max(wait.Exactly, 1)
	seen := 0
	for {
		frame, readErr := session.Link.Read(ctx, deadline)
		if readErr != nil {
			return fmt.Errorf("wait for %q until %q: %w", wait.Event, wait.Until, readErr)
		}
		ended, counted, tallyErr := tallyFrame(frame, wait, match, untilMatch)
		if tallyErr != nil {
			return fmt.Errorf("wait for %q until %q: %w", wait.Event, wait.Until, tallyErr)
		}
		if ended {
			return countMatches(wait, seen, want)
		}
		seen += counted
	}
}

func countsFrame(
	frame client.Frame,
	event string,
	match map[string]any,
) (
	bool,
	error,
) {
	if !frame.Is(event) {
		return false, nil
	}
	return frameHolds(frame, match)
}

func countMatches(
	wait scenario.WaitFor,
	seen int,
	want int,
) error {
	if seen == want {
		return nil
	}
	return fmt.Errorf("wait for %q until %q: saw %d matching frames, want %d: %w", wait.Event, wait.Until, seen, want, ErrUnexpected)
}

func subscribeTo(
	session Session,
	scope string,
) error {
	if scope == "" {
		return nil
	}
	expanded, err := session.Scope.ExpandText(scope)
	if err != nil {
		return err
	}
	return session.Streams.Subscribe(expanded)
}

func frameHolds(
	frame client.Frame,
	match map[string]any,
) (
	held bool,
	err error,
) {
	if len(match) == 0 {
		return true, nil
	}
	root, err := decode(frame.Raw)
	if err != nil {
		return false, err
	}
	for pointer, want := range match {
		got := lookup(root, pointer)
		if !sameValue(got, want) {
			return false, nil
		}
	}
	return true, nil
}

func tallyFrame(
	frame client.Frame,
	wait scenario.WaitFor,
	match map[string]any,
	untilMatch map[string]any,
) (
	ended bool,
	counted int,
	err error,
) {
	if frame.Is(wait.Until) {
		ended, err = frameHolds(frame, untilMatch)
		return ended, 0, err
	}
	matched, err := countsFrame(frame, wait.Event, match)
	if matched {
		counted = 1
	}
	return false, counted, err
}
