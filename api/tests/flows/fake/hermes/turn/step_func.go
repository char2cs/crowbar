package turn

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

var ErrActionType = errors.New("hermes: step carries an unexpected action")

type stepFunc func(ctx context.Context, t *Turn, action script.Action) error

func typed[A script.Action](
	do func(t *Turn, ctx context.Context, action A) error,
) stepFunc {
	return func(
		ctx context.Context,
		t *Turn,
		action script.Action,
	) error {
		asserted, matches := action.(A)
		if !matches {
			return fmt.Errorf("run step: %T: %w", action, ErrActionType)
		}
		return do(t, ctx, asserted)
	}
}

func bare(
	do func(t *Turn, ctx context.Context) error,
) stepFunc {
	return func(
		ctx context.Context,
		t *Turn,
		_ script.Action,
	) error {
		return do(t, ctx)
	}
}

func (t *Turn) execute(
	ctx context.Context,
	list []script.Step,
) error {
	handlers := stepHandlers()
	for _, step := range list {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := handlers[step.Kind](ctx, t, step.Action); err != nil {
			return err
		}
	}
	return nil
}

func stepHandlers() map[script.Kind]stepFunc {
	return map[script.Kind]stepFunc{
		script.KindText:        typed((*Turn).text),
		script.KindEcho:        typed((*Turn).echo),
		script.KindReason:      typed((*Turn).reason),
		script.KindSleep:       typed((*Turn).sleep),
		script.KindHang:        bare((*Turn).hang),
		script.KindGarbage:     typed((*Turn).garbage),
		script.KindPost:        typed((*Turn).post),
		script.KindTool:        typed((*Turn).tool),
		script.KindAsk:         typed((*Turn).askStep),
		script.KindElicit:      typed((*Turn).elicit),
		script.KindSubagent:    typed((*Turn).subagent),
		script.KindTelemetry:   typed((*Turn).telemetry),
		script.KindRepeat:      typed((*Turn).repeat),
		script.KindSlowExit:    typed((*Turn).slowExit),
		script.KindLoseSession: bare((*Turn).loseSession),
		script.KindStop:        typed((*Turn).stop),
		script.KindFail:        typed((*Turn).fail),
		script.KindExit:        typed((*Turn).exit),
		script.KindMCP:         typed((*Turn).mcp),
		script.KindPlan:        bare((*Turn).unemitted),
		script.KindPlanStep:    bare((*Turn).unemitted),
		script.KindDiff:        bare((*Turn).unemitted),
		script.KindCompact:     bare((*Turn).unemitted),
		script.KindScreen:      bare((*Turn).unemitted),
	}
}

func (t *Turn) unemitted(context.Context) error {
	return nil
}
