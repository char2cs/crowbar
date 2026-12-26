package play

import (
	"context"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/look"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/request"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/touch"
	"github.com/char2cs/crowbar/api/tests/flows/variant/treat"
)

const movedSuffix = "-moved"

func runWhen(
	ctx context.Context,
	session stage.Session,
	steps []script.Step,
	treatment treat.Plan,
) error {
	total := len(steps)
	for done, step := range steps {
		if err := treatment.Between(ctx, done, total); err != nil {
			return err
		}
		attempt := func(ctx context.Context) error {
			return runOrRefuse(ctx, session, step, treatment.Refused)
		}
		if err := treatment.Attempt(ctx, step, attempt); err != nil {
			return fmt.Errorf("when step %d: %w", done+1, err)
		}
		if err := treatment.After(ctx, step.ID); err != nil {
			return fmt.Errorf("when step %d: after %q: %w", done+1, step.ID, err)
		}
	}
	return treatment.Between(ctx, total, total)
}

func runOrRefuse(
	ctx context.Context,
	session stage.Session,
	step script.Step,
	refused refuse.Refusal,
) error {
	call := refuse.CallOf(step)
	unrefusable := call == nil || writtenForExtOff(step)
	if unrefusable || !refused(*call) {
		return runStep(ctx, session, step)
	}
	return refuse.Step(ctx, session, step)
}

func writtenForExtOff(
	step script.Step,
) bool {
	return slices.Equal(step.OnlyIn, []condition.Variant{condition.VariantExtOff})
}

func runStep(
	ctx context.Context,
	session stage.Session,
	step script.Step,
) error {
	to := request.Destination{Host: step.Host, As: step.As, Capture: step.Capture}
	switch {
	case step.Post != nil:
		return request.CallAPI(ctx, session, to, *step.Post)
	case step.Get != nil:
		return request.CallAPI(ctx, session, to, *step.Get)
	case step.GetUntil != nil:
		return request.CallAPIUntil(ctx, session, to, *step.GetUntil)
	case step.CLI != nil:
		return request.CallCLI(ctx, session, to, *step.CLI)
	case step.WaitFor != nil:
		return waitFor(ctx, session, *step.WaitFor)
	case step.ClockAdvance != nil:
		return look.AdvanceClock(ctx, session, *step.ClockAdvance)
	case step.Fault != nil:
		return session.Faults.Inject(ctx, *step.Fault)
	case drivesPane(step):
		return runPaneStep(ctx, session, step)
	case step.ShellWait != nil:
		return look.CheckShell(ctx, session, step.ShellWait.ShellCheck)
	case step.Relink != nil:
		return relink(session, *step.Relink)
	case step.Paste != nil:
		return touch.PasteClipboard(ctx, session, *step.Paste)
	case touch.IsPointerStep(step):
		return touch.RunPointerStep(ctx, session, step)
	case step.Key != "":
		return touch.PressKey(ctx, session, step.Key)
	default:
		return touch.TypeText(ctx, session, step.Type)
	}
}

func runPaneStep(
	ctx context.Context,
	session stage.Session,
	step script.Step,
) error {
	switch {
	case step.PaneEval != nil:
		return look.EvalPane(ctx, session, *step.PaneEval)
	case step.PaneCheck != nil:
		return look.CheckPane(ctx, session, *step.PaneCheck)
	default:
		return look.QueryPane(ctx, session, *step.PaneQuery)
	}
}

func relink(
	session stage.Session,
	link invoke.Relink,
) error {
	path, err := session.Scope.ExpandText(link.Path)
	if err != nil {
		return fmt.Errorf("relink %s: %w", link.Path, err)
	}
	target, err := displaced(session, path, link.To)
	if err != nil {
		return fmt.Errorf("relink %s: %w", path, err)
	}
	if err = os.Symlink(target, path); err != nil {
		return fmt.Errorf("relink %s: %w", path, err)
	}
	return nil
}

func displaced(
	session stage.Session,
	path string,
	to string,
) (
	target string,
	err error,
) {
	if to == "" {
		return path + movedSuffix, os.Rename(path, path+movedSuffix)
	}
	if target, err = session.Scope.ExpandText(to); err != nil {
		return "", err
	}
	if _, err = os.Stat(target); err != nil {
		return "", err
	}
	return target, os.RemoveAll(path)
}

func waitFor(
	ctx context.Context,
	session stage.Session,
	wait invoke.WaitFor,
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
	session stage.Session,
	wait invoke.WaitFor,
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
	wait invoke.WaitFor,
	seen int,
	want int,
) error {
	if seen == want {
		return nil
	}
	return fmt.Errorf("wait for %q until %q: saw %d matching frames, want %d: %w", wait.Event, wait.Until, seen, want, ledger.ErrUnexpected)
}

func subscribeTo(
	session stage.Session,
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
	root, err := ledger.Decode(frame.Raw)
	if err != nil {
		return false, err
	}
	for pointer, want := range match {
		got := ledger.Lookup(root, pointer)
		if !ledger.SameValue(got, want) {
			return false, nil
		}
	}
	return true, nil
}

func tallyFrame(
	frame client.Frame,
	wait invoke.WaitFor,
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
