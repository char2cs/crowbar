package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

const (
	eventTurnStop = "turn_stop"
	promptSettle  = time.Second
	submitKey     = "\r"
)

func turn(
	ctx context.Context,
	l Host,
	terminal *process.Term,
) step.Outcome {
	if !l.Options().Turn {
		return step.Skip(stepTurn, "not requested (--turn runs one real model turn)")
	}
	start := time.Now()
	if failure, submitted := submitPrompt(l, terminal); !submitted {
		return failure
	}
	return awaitTurnStop(ctx, l, terminal, start)
}

func submitPrompt(
	l Host,
	terminal *process.Term,
) (
	failure step.Outcome,
	submitted bool,
) {
	if err := terminal.Send(l.Options().Prompt); err != nil {
		return step.Fail(stepTurn, err.Error()), false
	}
	if ended, _ := terminal.Exited(promptSettle); ended {
		return step.Fail(stepTurn, "the CLI exited while the prompt was typed"), false
	}
	if err := terminal.Send(submitKey); err != nil {
		return step.Fail(stepTurn, err.Error()), false
	}
	return step.Outcome{}, true
}

func awaitTurnStop(
	ctx context.Context,
	l Host,
	terminal *process.Term,
	start time.Time,
) step.Outcome {
	deadline := start.Add(l.Options().TurnTimeout)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		if l.HasHook(eventTurnStop) {
			stopped := step.Pass(stepTurn, "the turn ended and reported turn_stop")
			stopped.Elapsed = time.Since(start)
			return stopped
		}
		if ended, code := terminal.Exited(pollEvery); ended {
			return step.Fail(stepTurn, fmt.Sprintf("exited %d mid-turn: %s", code, process.Tail(terminal.Text(), screenTail)))
		}
	}
	return step.Fail(stepTurn, fmt.Sprintf("no turn_stop within %s: %s", l.Options().TurnTimeout, process.Tail(terminal.Text(), screenTail)))
}
