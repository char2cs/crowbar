package session

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
)

type stepHandler func(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error

type turn struct {
	session  *Session
	id       string
	prompt   string
	lastText string
	ended    bool
	count    int
}

func actionOf[T any](
	step sequence.Step,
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
	steps []sequence.Step,
	scope payload.Scope,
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
	step sequence.Step,
	scope payload.Scope,
) error {
	if step.Kind == stepkind.KindReceipt || step.Kind == stepkind.KindRefuse {
		return nil
	}
	handler, known := t.handlers()[step.Kind]
	if !known {
		return fmt.Errorf("run step %q: %w", string(step.Kind), stepkind.ErrUnknownKind)
	}
	return handler(ctx, step, scope)
}

func (t *turn) handlers() map[stepkind.Kind]stepHandler {
	return map[stepkind.Kind]stepHandler{
		stepkind.KindText:        t.text,
		stepkind.KindEcho:        t.echo,
		stepkind.KindReason:      t.reason,
		stepkind.KindSleep:       t.sleep,
		stepkind.KindHang:        t.hang,
		stepkind.KindGarbage:     t.garbage,
		stepkind.KindPost:        t.Post,
		stepkind.KindTool:        t.tool,
		stepkind.KindAsk:         t.ask,
		stepkind.KindElicit:      t.elicit,
		stepkind.KindSubagent:    t.subagent,
		stepkind.KindPlan:        t.plan,
		stepkind.KindPlanStep:    t.planStep,
		stepkind.KindTelemetry:   t.telemetry,
		stepkind.KindDiff:        t.diff,
		stepkind.KindCompact:     t.compact,
		stepkind.KindRepeat:      t.repeat,
		stepkind.KindSlowExit:    t.slowExit,
		stepkind.KindLoseSession: t.loseSession,
		stepkind.KindStop:        t.stopStep,
		stepkind.KindFail:        t.fail,
		stepkind.KindScreen:      t.paint,
		stepkind.KindExit:        t.exit,
		stepkind.KindMCP:         t.mcp,
		stepkind.KindDraft:       t.draft,
		stepkind.KindJoin:        t.join,
		stepkind.KindIgnore:      t.ignore,
		stepkind.KindQuitStop:    t.quitStop,
		stepkind.KindRetry:       t.retry,
		stepkind.KindRelease:     t.release,
	}
}

func (t *turn) emit(
	ctx context.Context,
	event string,
	target string,
	payload payload.Payload,
) hook.Answer {
	return t.session.config.Emitter.Emit(ctx, event, target, payload)
}

func (t *turn) screen() *terminal.Screen {
	return t.session.config.Screen
}

func (t *turn) pause(
	ctx context.Context,
	ms int,
) {
	t.session.config.Sleeper(ctx, ms)
}

func (t *turn) wire() wire.Wire {
	return t.session.Wire
}

func (t *turn) next() int {
	t.count++
	return t.count
}
