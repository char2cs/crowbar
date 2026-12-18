package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	threadattached "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/attached"
)

type ProcessHandover struct {
	conns    *RunnerConns
	attached *threadattached.Attached[*spawn.AliasDescriptor]
	live     *RunnerLive
	exits    RunnerExits
}

func NewProcessHandover(
	conns *RunnerConns,
	attached *threadattached.Attached[*spawn.AliasDescriptor],
	live *RunnerLive,
	exits RunnerExits,
) *ProcessHandover {
	return &ProcessHandover{conns: conns, attached: attached, live: live, exits: exits}
}

func (h *ProcessHandover) HandOver(
	runnerID string,
) {
	if conn, ok := h.conns.Get(runnerID); ok {
		conn.Detach()
	}
}

func (h *ProcessHandover) HasAnother(
	runnerID string,
) bool {
	if _, showing := h.attached.Get(runnerID); showing {
		return true
	}
	if _, connected := h.conns.Get(runnerID); connected {
		return true
	}
	runner, ok := h.live.ByRunner(runnerID)
	return ok && runner.TerminalSession != ""
}

func (h *ProcessHandover) ExitUnlessAnother(
	ctx context.Context,
	runnerID string,
) {
	ctx = context.WithoutCancel(ctx)
	if h.HasAnother(runnerID) {
		return
	}
	h.exits.Reconcile(ctx, runnerID)
}
