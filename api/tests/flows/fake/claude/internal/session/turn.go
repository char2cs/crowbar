package session

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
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
	if step.Kind == contract.KindReceipt || step.Kind == contract.KindRefuse {
		return nil
	}
	handler, known := t.handlers()[step.Kind]
	if !known {
		return fmt.Errorf("run step %q: %w", string(step.Kind), contract.ErrUnknownKind)
	}
	return handler(ctx, step, scope)
}

func (t *turn) handlers() map[contract.Kind]func(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	return map[contract.Kind]func(
		ctx context.Context,
		step sequence.Step,
		scope payload.Scope,
	) error{
		contract.KindText:        t.text,
		contract.KindEcho:        t.echo,
		contract.KindReason:      t.reason,
		contract.KindSleep:       t.sleep,
		contract.KindHang:        t.hang,
		contract.KindHold:        t.holdUntil,
		contract.KindGarbage:     t.garbage,
		contract.KindPost:        t.Post,
		contract.KindTool:        t.tool,
		contract.KindAsk:         t.ask,
		contract.KindElicit:      t.elicit,
		contract.KindSubagent:    t.subagent,
		contract.KindPlan:        t.plan,
		contract.KindPlanStep:    t.planStep,
		contract.KindTelemetry:   t.telemetry,
		contract.KindDiff:        t.diff,
		contract.KindCompact:     t.compact,
		contract.KindRepeat:      t.repeat,
		contract.KindSlowExit:    t.slowExit,
		contract.KindLoseSession: t.loseSession,
		contract.KindStop:        t.stopStep,
		contract.KindFail:        t.fail,
		contract.KindScreen:      t.paint,
		contract.KindExit:        t.exit,
		contract.KindMCP:         t.mcp,
		contract.KindDraft:       t.draft,
		contract.KindJoin:        t.join,
		contract.KindIgnore:      t.ignore,
		contract.KindQuitStop:    t.quitStop,
		contract.KindRetry:       t.retry,
		contract.KindRelease:     t.release,
	}
}

func (t *turn) emit(
	ctx context.Context,
	event string,
	target string,
	body payload.Payload,
) hook.Answer {
	return t.session.config.Emitter.Emit(ctx, event, target, body)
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
