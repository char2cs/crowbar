package lifecycle

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type SpawnTeardown struct {
	terminal port.Terminal
	conns    *RunnerConns
}

func NewSpawnTeardown(
	terminal port.Terminal,
	conns *RunnerConns,
) *SpawnTeardown {
	return &SpawnTeardown{terminal: terminal, conns: conns}
}

func (t *SpawnTeardown) Teardown(
	ctx context.Context,
	threadID string,
	runnerID string,
	terminalSessionID string,
	cause error,
) error {
	err := t.terminal.TerminateGraceful(ctx, terminalSessionID)
	if err != nil && !errors.Is(err, terminal.ErrSessionNotFound) {
		slog.WarnContext(ctx, "lifecycle: spawn runner: teardown of a failed spawn",
			"thread_id", threadID, "runner_id", runnerID, "terminal_session_id", terminalSessionID, "err", err)
	}
	t.conns.Drop(runnerID)
	return cause
}
