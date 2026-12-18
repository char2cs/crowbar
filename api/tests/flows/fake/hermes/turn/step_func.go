package turn

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
)

var ErrActionType = errors.New("hermes: step carries an unexpected action")

type stepFunc func(ctx context.Context, t *Turn, action contract.Action) error

func typed[A contract.Action](
	do func(t *Turn, ctx context.Context, action A) error,
) stepFunc {
	return func(
		ctx context.Context,
		t *Turn,
		action contract.Action,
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
		_ contract.Action,
	) error {
		return do(t, ctx)
	}
}

func (t *Turn) execute(
	ctx context.Context,
	list []sequence.Step,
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

func stepHandlers() map[stepkind.Kind]stepFunc {
	return map[stepkind.Kind]stepFunc{
		stepkind.KindText:        typed((*Turn).text),
		stepkind.KindEcho:        typed((*Turn).echo),
		stepkind.KindReason:      typed((*Turn).reason),
		stepkind.KindSleep:       typed((*Turn).sleep),
		stepkind.KindHang:        bare((*Turn).hang),
		stepkind.KindGarbage:     typed((*Turn).garbage),
		stepkind.KindPost:        typed((*Turn).post),
		stepkind.KindTool:        typed((*Turn).tool),
		stepkind.KindAsk:         typed((*Turn).askStep),
		stepkind.KindElicit:      typed((*Turn).elicit),
		stepkind.KindSubagent:    typed((*Turn).subagent),
		stepkind.KindTelemetry:   typed((*Turn).telemetry),
		stepkind.KindRepeat:      typed((*Turn).repeat),
		stepkind.KindSlowExit:    typed((*Turn).slowExit),
		stepkind.KindLoseSession: bare((*Turn).loseSession),
		stepkind.KindStop:        typed((*Turn).stop),
		stepkind.KindFail:        typed((*Turn).fail),
		stepkind.KindExit:        typed((*Turn).exit),
		stepkind.KindMCP:         typed((*Turn).mcp),
		stepkind.KindPlan:        bare((*Turn).unemitted),
		stepkind.KindPlanStep:    bare((*Turn).unemitted),
		stepkind.KindDiff:        bare((*Turn).unemitted),
		stepkind.KindCompact:     bare((*Turn).unemitted),
		stepkind.KindScreen:      bare((*Turn).unemitted),
	}
}

func (t *Turn) unemitted(context.Context) error {
	return nil
}
