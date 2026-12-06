package codex

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func playSleep(
	ctx context.Context,
	t *turn,
	sleep *script.Sleep,
) error {
	return t.pause(ctx, sleep.MS)
}

func playHang(
	ctx context.Context,
	_ *turn,
) error {
	<-ctx.Done()
	return fmt.Errorf("hang: %w", context.Cause(ctx))
}

func playRepeat(
	ctx context.Context,
	t *turn,
	repeat *script.Repeat,
) error {
	for range max(repeat.Times, 1) {
		if err := playSteps(ctx, t, repeat.Steps); err != nil {
			return err
		}
	}
	return nil
}

func playGarbage(
	_ context.Context,
	t *turn,
	garbage *script.Garbage,
) error {
	if garbage.Raw != "" {
		return t.conn.wire.raw(garbage.Raw)
	}
	return t.conn.wire.notify(garbage.Event, map[string]any{})
}

func playLoseSession(
	_ context.Context,
	t *turn,
) error {
	t.conn.app.sessions.Refuse(t.thread)
	return nil
}

func playSlowExit(
	_ context.Context,
	t *turn,
	sleep *script.Sleep,
) error {
	t.conn.exitDelayMS.Store(int64(sleep.MS))
	return nil
}

func playStop(
	_ context.Context,
	_ *turn,
	stop *script.Stop,
) error {
	return &turnEnd{Status: stoppedStatus(stop.Status), Message: stop.Message}
}

func stoppedStatus(
	status string,
) string {
	switch status {
	case statusInterrupted, statusFailed:
		return status
	}
	return statusCompleted
}

func playFail(
	_ context.Context,
	_ *turn,
	fail *script.Fail,
) error {
	reason := fail.Reason
	if reason == "" {
		reason = defaultFailure
	}
	return &turnEnd{Status: statusFailed, Reason: reason, Kind: fail.Kind, Detail: fail.Detail}
}

func playExit(
	_ context.Context,
	_ *turn,
	exit *script.Exit,
) error {
	return &ExitError{Code: exit.ExitCode()}
}
