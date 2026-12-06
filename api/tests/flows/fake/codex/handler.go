package codex

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

var errPayload = errors.New("codex: step payload does not match its kind")

type handler func(
	ctx context.Context,
	t *turn,
	action script.Action,
) error

func handlerFor(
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
		script.KindText:        typed(playText),
		script.KindEcho:        typed(playEcho),
		script.KindReason:      typed(playReason),
		script.KindSleep:       typed(playSleep),
		script.KindHang:        bare(playHang),
		script.KindGarbage:     typed(playGarbage),
		script.KindTool:        typed(playTool),
		script.KindAsk:         typed(playAsk),
		script.KindElicit:      typed(playElicit),
		script.KindSubagent:    typed(playSubagent),
		script.KindPlan:        typed(playPlan),
		script.KindTelemetry:   typed(playTelemetry),
		script.KindDiff:        typed(playDiff),
		script.KindCompact:     typed(playCompact),
		script.KindRepeat:      typed(playRepeat),
		script.KindSlowExit:    typed(playSlowExit),
		script.KindLoseSession: bare(playLoseSession),
		script.KindStop:        typed(playStop),
		script.KindFail:        typed(playFail),
		script.KindExit:        typed(playExit),
	}
}

func typed[A script.Action](
	play func(ctx context.Context, t *turn, payload A) error,
) handler {
	return func(
		ctx context.Context,
		t *turn,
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
	play func(ctx context.Context, t *turn) error,
) handler {
	return func(
		ctx context.Context,
		t *turn,
		_ script.Action,
	) error {
		return play(ctx, t)
	}
}
