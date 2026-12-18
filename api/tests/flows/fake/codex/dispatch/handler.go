package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/play"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

var (
	ErrUnsupportedStep = errors.New("codex: step has no app-server wire")
	errPayload         = errors.New("codex: step payload does not match its kind")
)

type handler func(
	ctx context.Context,
	t *turn.Turn,
	action script.Action,
) error

func HandlerFor(
	kind script.Kind,
) (
	play handler,
	known bool,
) {
	play, known = handlers()[kind]
	return play, known
}

func handlers() map[script.Kind]handler {
	return map[script.Kind]handler{
		script.KindText:        typed(play.PlayText),
		script.KindEcho:        typed(play.PlayEcho),
		script.KindReason:      typed(play.PlayReason),
		script.KindSleep:       typed(play.PlaySleep),
		script.KindHang:        bare(play.PlayHang),
		script.KindGarbage:     typed(play.PlayGarbage),
		script.KindTool:        typed(play.PlayTool),
		script.KindAsk:         typed(play.PlayAsk),
		script.KindElicit:      typed(play.PlayElicit),
		script.KindSubagent:    typed(play.PlaySubagent),
		script.KindPlan:        typed(play.PlayPlan),
		script.KindTelemetry:   typed(play.PlayTelemetry),
		script.KindDiff:        typed(play.PlayDiff),
		script.KindCompact:     typed(play.PlayCompact),
		script.KindRepeat:      typed(play.PlayRepeat),
		script.KindSlowExit:    typed(play.PlaySlowExit),
		script.KindLoseSession: bare(play.PlayLoseSession),
		script.KindStop:        typed(play.PlayStop),
		script.KindFail:        typed(play.PlayFail),
		script.KindExit:        typed(play.PlayExit),
	}
}

func typed[A script.Action](
	play func(ctx context.Context, t *turn.Turn, payload A) error,
) handler {
	return func(
		ctx context.Context,
		t *turn.Turn,
		action script.Action,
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
		_ script.Action,
	) error {
		return play(ctx, t)
	}
}
