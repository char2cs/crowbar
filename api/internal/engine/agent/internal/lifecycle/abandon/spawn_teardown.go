package abandon

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnTeardown interface {
	Teardown(
		ctx context.Context,
		threadID string,
		runnerID string,
		terminalSessionID string,
		cause error,
	) error
}

type spawnTeardown struct {
	terminal port.Terminal
	conns    *live.RunnerConns
}

func NewSpawnTeardown(
	terminal port.Terminal,
	conns *live.RunnerConns,
) SpawnTeardown {
	return &spawnTeardown{terminal: terminal, conns: conns}
}

func (t *spawnTeardown) Teardown(
	ctx context.Context,
	threadID string,
	runnerID string,
	terminalSessionID string,
	cause error,
) error {
	err := t.terminal.TerminateGraceful(ctx, terminalSessionID)
	if err != nil && !errors.Is(err, port.ErrTerminalSessionNotFound) {
		slog.WarnContext(ctx, "lifecycle: spawn runner: teardown of a failed spawn",
			"thread_id", threadID, "runner_id", runnerID, "terminal_session_id", terminalSessionID, "err", err)
	}
	t.conns.Drop(runnerID)
	return cause
}
