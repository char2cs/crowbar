package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/play"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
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
	kind stepkind.Kind,
) (
	play handler,
	known bool,
) {
	play, known = handlers()[kind]
	return play, known
}

func handlers() map[stepkind.Kind]handler {
	return map[stepkind.Kind]handler{
		stepkind.KindText:        typed(play.Text),
		stepkind.KindEcho:        typed(play.Echo),
		stepkind.KindReason:      typed(play.Reason),
		stepkind.KindSleep:       typed(play.Sleep),
		stepkind.KindHang:        bare(play.Hang),
		stepkind.KindGarbage:     typed(play.Garbage),
		stepkind.KindTool:        typed(play.Tool),
		stepkind.KindAsk:         typed(play.Ask),
		stepkind.KindElicit:      typed(play.Elicit),
		stepkind.KindSubagent:    typed(play.Subagent),
		stepkind.KindPlan:        typed(play.Plan),
		stepkind.KindTelemetry:   typed(play.Telemetry),
		stepkind.KindDiff:        typed(play.Diff),
		stepkind.KindCompact:     typed(play.Compact),
		stepkind.KindRepeat:      typed(play.Repeat),
		stepkind.KindSlowExit:    typed(play.SlowExit),
		stepkind.KindLoseSession: bare(play.LoseSession),
		stepkind.KindStop:        typed(play.Stop),
		stepkind.KindFail:        typed(play.Fail),
		stepkind.KindExit:        typed(play.Exit),
	}
}

func typed[A contract.Action](
	play func(ctx context.Context, t *turn.Turn, payload A) error,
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
		return play(ctx, t, payload)
	}
}

func bare(
	play func(ctx context.Context, t *turn.Turn) error,
) handler {
	return func(
		ctx context.Context,
		t *turn.Turn,
		_ contract.Action,
	) error {
		return play(ctx, t)
	}
}
