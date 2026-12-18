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
		stepkind.KindText:        typed(play.PlayText),
		stepkind.KindEcho:        typed(play.PlayEcho),
		stepkind.KindReason:      typed(play.PlayReason),
		stepkind.KindSleep:       typed(play.PlaySleep),
		stepkind.KindHang:        bare(play.PlayHang),
		stepkind.KindGarbage:     typed(play.PlayGarbage),
		stepkind.KindTool:        typed(play.PlayTool),
		stepkind.KindAsk:         typed(play.PlayAsk),
		stepkind.KindElicit:      typed(play.PlayElicit),
		stepkind.KindSubagent:    typed(play.PlaySubagent),
		stepkind.KindPlan:        typed(play.PlayPlan),
		stepkind.KindTelemetry:   typed(play.PlayTelemetry),
		stepkind.KindDiff:        typed(play.PlayDiff),
		stepkind.KindCompact:     typed(play.PlayCompact),
		stepkind.KindRepeat:      typed(play.PlayRepeat),
		stepkind.KindSlowExit:    typed(play.PlaySlowExit),
		stepkind.KindLoseSession: bare(play.PlayLoseSession),
		stepkind.KindStop:        typed(play.PlayStop),
		stepkind.KindFail:        typed(play.PlayFail),
		stepkind.KindExit:        typed(play.PlayExit),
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
