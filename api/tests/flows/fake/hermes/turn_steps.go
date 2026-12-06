package hermesfake

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func (t *turn) execute(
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
		script.KindText:        typed((*turn).text),
		script.KindEcho:        typed((*turn).echo),
		script.KindReason:      typed((*turn).reason),
		script.KindSleep:       typed((*turn).sleep),
		script.KindHang:        bare((*turn).hang),
		script.KindGarbage:     typed((*turn).garbage),
		script.KindPost:        typed((*turn).post),
		script.KindTool:        typed((*turn).tool),
		script.KindAsk:         typed((*turn).askStep),
		script.KindElicit:      typed((*turn).elicit),
		script.KindSubagent:    typed((*turn).subagent),
		script.KindTelemetry:   typed((*turn).telemetry),
		script.KindRepeat:      typed((*turn).repeat),
		script.KindSlowExit:    typed((*turn).slowExit),
		script.KindLoseSession: bare((*turn).loseSession),
		script.KindStop:        typed((*turn).stop),
		script.KindFail:        typed((*turn).fail),
		script.KindExit:        typed((*turn).exit),
		script.KindMCP:         typed((*turn).mcp),
		script.KindPlan:        bare((*turn).unemitted),
		script.KindPlanStep:    bare((*turn).unemitted),
		script.KindDiff:        bare((*turn).unemitted),
		script.KindCompact:     bare((*turn).unemitted),
		script.KindScreen:      bare((*turn).unemitted),
	}
}

func (t *turn) unemitted(context.Context) error {
	return nil
}
