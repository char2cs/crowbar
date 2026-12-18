package play

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

func PlaySleep(
	ctx context.Context,
	t *turn.Turn,
	sleep *disrupt.Sleep,
) error {
	return t.Pause(ctx, sleep.MS)
}

func PlayHang(
	ctx context.Context,
	_ *turn.Turn,
) error {
	<-ctx.Done()
	return fmt.Errorf("hang: %w", context.Cause(ctx))
}

func PlayRepeat(
	ctx context.Context,
	t *turn.Turn,
	repeat *sequence.Repeat,
) error {
	for range max(repeat.Times, 1) {
		if err := t.Env.Play(ctx, t, repeat.Steps); err != nil {
			return err
		}
	}
	return nil
}

func PlayGarbage(
	_ context.Context,
	t *turn.Turn,
	garbage *disrupt.Garbage,
) error {
	if garbage.Raw != "" {
		return t.Env.Wire.Raw(garbage.Raw)
	}
	return t.Env.Wire.Notify(garbage.Event, map[string]any{})
}

func PlayLoseSession(
	_ context.Context,
	t *turn.Turn,
) error {
	return t.Env.Sessions.Refuse(t.Thread)
}

func PlaySlowExit(
	_ context.Context,
	t *turn.Turn,
	sleep *disrupt.Sleep,
) error {
	t.Env.ExitDelayMS.Store(int64(sleep.MS))
	return nil
}

func PlayStop(
	_ context.Context,
	_ *turn.Turn,
	stop *sequence.Stop,
) error {
	return &turn.TurnEnd{Status: stoppedStatus(stop.Status), Message: stop.Message}
}

func stoppedStatus(
	status string,
) string {
	switch status {
	case wire.StatusInterrupted, wire.StatusFailed:
		return status
	}
	return wire.StatusCompleted
}

func PlayFail(
	_ context.Context,
	_ *turn.Turn,
	fail *disrupt.Fail,
) error {
	reason := fail.Reason
	if reason == "" {
		reason = wire.DefaultFailure
	}
	return &turn.TurnEnd{Status: wire.StatusFailed, Reason: reason, Kind: fail.Kind, Detail: fail.Detail}
}

func PlayExit(
	_ context.Context,
	_ *turn.Turn,
	exit *disrupt.Exit,
) error {
	return &port.ExitError{Code: exit.ExitCode()}
}
