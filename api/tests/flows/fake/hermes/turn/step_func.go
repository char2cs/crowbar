package turn

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"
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
		if !step.AppliesTo(t.Prompt) {
			continue
		}
		if err := handlers[step.Kind](ctx, t, step.Action); err != nil {
			return err
		}
	}
	return nil
}

func stepHandlers() map[contract.Kind]stepFunc {
	return map[contract.Kind]stepFunc{
		contract.KindText:        typed((*Turn).text),
		contract.KindEcho:        typed((*Turn).echo),
		contract.KindReason:      typed((*Turn).reason),
		contract.KindSleep:       typed((*Turn).sleep),
		contract.KindHang:        bare((*Turn).hang),
		contract.KindGarbage:     typed((*Turn).garbage),
		contract.KindPost:        typed((*Turn).post),
		contract.KindTool:        typed((*Turn).tool),
		contract.KindAsk:         typed((*Turn).askStep),
		contract.KindElicit:      typed((*Turn).elicit),
		contract.KindSubagent:    typed((*Turn).subagent),
		contract.KindTelemetry:   typed((*Turn).telemetry),
		contract.KindRepeat:      typed((*Turn).repeat),
		contract.KindSlowExit:    typed((*Turn).slowExit),
		contract.KindLoseSession: bare((*Turn).loseSession),
		contract.KindStop:        typed((*Turn).stop),
		contract.KindFail:        typed((*Turn).fail),
		contract.KindExit:        typed((*Turn).exit),
		contract.KindMCP:         typed((*Turn).mcp),
		contract.KindPlan:        bare((*Turn).unemitted),
		contract.KindPlanStep:    bare((*Turn).unemitted),
		contract.KindDiff:        bare((*Turn).unemitted),
		contract.KindCompact:     bare((*Turn).unemitted),
		contract.KindScreen:      bare((*Turn).unemitted),
	}
}

func (t *Turn) unemitted(context.Context) error {
	return nil
}
