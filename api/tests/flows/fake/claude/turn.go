package main

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

type turn struct {
	session  *Session
	id       string
	prompt   string
	lastText string
	ended    bool
	count    int
}

func actionOf[T any](
	step script.Step,
) T {
	typed, ok := any(step.Action).(*T)
	if !ok || typed == nil {
		var zero T
		return zero
	}
	return *typed
}

func (t *turn) play(
	ctx context.Context,
	steps []script.Step,
	scope Scope,
) error {
	for _, step := range steps {
		if t.ended || ctx.Err() != nil {
			return ctx.Err()
		}
		if !step.AppliesTo(t.prompt) {
			continue
		}
		if err := t.run(ctx, step, scope); err != nil {
			return err
		}
	}
	return nil
}

func (t *turn) run(
	ctx context.Context,
	step script.Step,
	scope Scope,
) error {
	if step.Kind == script.KindReceipt || step.Kind == script.KindRefuse {
		return nil
	}
	handler, known := t.handlers()[step.Kind]
	if !known {
		return fmt.Errorf("run step %q: %w", string(step.Kind), script.ErrUnknownKind)
	}
	return handler(ctx, step, scope)
}

func (t *turn) handlers() map[script.Kind]stepHandler {
	return map[script.Kind]stepHandler{
		script.KindText:        t.text,
		script.KindEcho:        t.echo,
		script.KindReason:      t.reason,
		script.KindSleep:       t.sleep,
		script.KindHang:        t.hang,
		script.KindGarbage:     t.garbage,
		script.KindPost:        t.post,
		script.KindTool:        t.tool,
		script.KindAsk:         t.ask,
		script.KindElicit:      t.elicit,
		script.KindSubagent:    t.subagent,
		script.KindPlan:        t.plan,
		script.KindPlanStep:    t.planStep,
		script.KindTelemetry:   t.telemetry,
		script.KindDiff:        t.diff,
		script.KindCompact:     t.compact,
		script.KindRepeat:      t.repeat,
		script.KindSlowExit:    t.slowExit,
		script.KindLoseSession: t.loseSession,
		script.KindStop:        t.stopStep,
		script.KindFail:        t.fail,
		script.KindScreen:      t.paint,
		script.KindExit:        t.exit,
		script.KindMCP:         t.mcp,
		script.KindDraft:       t.draft,
		script.KindJoin:        t.join,
		script.KindIgnore:      t.ignore,
		script.KindQuitStop:    t.quitStop,
		script.KindRetry:       t.retry,
		script.KindRelease:     t.release,
	}
}

func (t *turn) emit(
	ctx context.Context,
	event string,
	target string,
	payload Payload,
) Answer {
	return t.session.config.Emitter.Emit(ctx, event, target, payload)
}

func (t *turn) screen() *Screen {
	return t.session.config.Screen
}

func (t *turn) pause(
	ctx context.Context,
	ms int,
) {
	t.session.config.Sleeper(ctx, ms)
}

func (t *turn) wire() Wire {
	return t.session.wire
}

func (t *turn) next() int {
	t.count++
	return t.count
}
