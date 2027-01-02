package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/play"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
)

var (
	ErrUnsupportedStep = errors.New("codex: step has no app-server wire")
	errPayload         = errors.New("codex: step payload does not match its kind")
)

type handler func(
	ctx context.Context,
	t *turn.Turn,
	action contract.Action,
) error

func HandlerFor(
	kind contract.Kind,
) (
	perform handler,
	known bool,
) {
	perform, known = handlers()[kind]
	return perform, known
}

func handlers() map[contract.Kind]handler {
	return map[contract.Kind]handler{
		contract.KindText:        typed(play.Text),
		contract.KindEcho:        typed(play.Echo),
		contract.KindReason:      typed(play.Reason),
		contract.KindSleep:       typed(play.Sleep),
		contract.KindHang:        bare(play.Hang),
		contract.KindGarbage:     typed(play.Garbage),
		contract.KindTool:        typed(play.Tool),
		contract.KindAsk:         typed(play.Ask),
		contract.KindElicit:      typed(play.Elicit),
		contract.KindSubagent:    typed(play.Subagent),
		contract.KindPlan:        typed(play.Plan),
		contract.KindTelemetry:   typed(play.Telemetry),
		contract.KindDiff:        typed(play.Diff),
		contract.KindCompact:     typed(play.Compact),
		contract.KindRepeat:      typed(play.Repeat),
		contract.KindSlowExit:    typed(play.SlowExit),
		contract.KindLoseSession: bare(play.LoseSession),
		contract.KindStop:        typed(play.Stop),
		contract.KindFail:        typed(play.Fail),
		contract.KindExit:        typed(play.Exit),
		contract.KindMCP:         typed(play.MCP),
	}
}

func typed[A contract.Action](
	perform func(ctx context.Context, t *turn.Turn, payload A) error,
) handler {
	return func(
		ctx context.Context,
		t *turn.Turn,
		action contract.Action,
	) error {
		payload, matches := action.(A)
		if !matches {
			return fmt.Errorf("play %T: %w", action, errPayload)
		}
		return perform(ctx, t, payload)
	}
}

func bare(
	perform func(ctx context.Context, t *turn.Turn) error,
) handler {
	return func(
		ctx context.Context,
		t *turn.Turn,
		_ contract.Action,
	) error {
		return perform(ctx, t)
	}
}
