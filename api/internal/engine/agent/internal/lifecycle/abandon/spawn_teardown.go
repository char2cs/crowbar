package abandon

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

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
	conns    registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewSpawnTeardown(
	terminal port.Terminal,
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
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
