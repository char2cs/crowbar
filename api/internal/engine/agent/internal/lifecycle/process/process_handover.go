package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Handover struct {
	Conns    *live.RunnerConns
	attached *thread.LiveAttached[*spawn.AliasDescriptor]
	Live     *live.RunnerLive
	Exits    live.RunnerExits
}

func NewHandover(
	conns *live.RunnerConns,
	attached *thread.LiveAttached[*spawn.AliasDescriptor],
	live *live.RunnerLive,
	exits live.RunnerExits,
) *Handover {
	return &Handover{Conns: conns, attached: attached, Live: live, Exits: exits}
}

func (h *Handover) HandOver(
	runnerID string,
) {
	if conn, ok := h.Conns.Get(runnerID); ok {
		conn.Detach()
	}
}

func (h *Handover) HasAnother(
	runnerID string,
) bool {
	if _, showing := h.attached.Get(runnerID); showing {
		return true
	}
	if _, connected := h.Conns.Get(runnerID); connected {
		return true
	}
	runner, ok := h.Live.ByRunner(runnerID)
	return ok && runner.TerminalSession != ""
}

func (h *Handover) ExitUnlessAnother(
	ctx context.Context,
	runnerID string,
) {
	ctx = context.WithoutCancel(ctx)
	if h.HasAnother(runnerID) {
		return
	}
	h.Exits.Reconcile(ctx, runnerID)
}
