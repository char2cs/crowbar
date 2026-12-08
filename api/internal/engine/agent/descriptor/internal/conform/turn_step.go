package conform

import (
	"context"
	"fmt"
	"time"
)

const (
	eventTurnStop = "turn_stop"
	promptSettle  = time.Second
	submitKey     = "\r"
)

func (l *live) turn(
	ctx context.Context,
	terminal *term,
) Step {
	if !l.opts.Turn {
		return skip(stepTurn, "not requested (--turn runs one real model turn)")
	}
	start := time.Now()
	if failure, submitted := l.submitPrompt(terminal); !submitted {
		return failure
	}
	return l.awaitTurnStop(ctx, terminal, start)
}

func (l *live) submitPrompt(terminal *term) (
	failure Step,
	submitted bool,
) {
	if err := terminal.send(l.opts.Prompt); err != nil {
		return fail(stepTurn, err.Error()), false
	}
	if ended, _ := terminal.exited(promptSettle); ended {
		return fail(stepTurn, "the CLI exited while the prompt was typed"), false
	}
	if err := terminal.send(submitKey); err != nil {
		return fail(stepTurn, err.Error()), false
	}
	return Step{}, true
}

func (l *live) awaitTurnStop(
	ctx context.Context,
	terminal *term,
	start time.Time,
) Step {
	deadline := start.Add(l.opts.TurnTimeout)
	for time.Now().Before(deadline) && ctx.Err() == nil {
		if l.hooks.has(eventTurnStop) {
			stopped := pass(stepTurn, "the turn ended and reported turn_stop")
			stopped.Elapsed = time.Since(start)
			return stopped
		}
		if ended, code := terminal.exited(pollEvery); ended {
			return fail(stepTurn, fmt.Sprintf("exited %d mid-turn: %s", code, tail(terminal.text(), screenTail)))
		}
	}
	return fail(stepTurn, fmt.Sprintf("no turn_stop within %s: %s", l.opts.TurnTimeout, tail(terminal.text(), screenTail)))
}
