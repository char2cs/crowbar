package process

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type handingOver struct {
	conns    registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	attached binding.Attached[*spawn.AliasDescriptor]
	live     table.Table[runlive.RunnerExit]
	exits    runnerdep.RunnerExits
}

func NewHandover(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	attached binding.Attached[*spawn.AliasDescriptor],
	live table.Table[runlive.RunnerExit],
	exits runnerdep.RunnerExits,
) Handover {
	return &handingOver{conns: conns, attached: attached, live: live, exits: exits}
}

func (h *handingOver) HandOver(
	runnerID string,
) {
	if conn, ok := h.conns.Get(runnerID); ok {
		conn.Detach()
	}
}

func (h *handingOver) HasAnother(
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

func (h *handingOver) ExitUnlessAnother(
	ctx context.Context,
	runnerID string,
) {
	ctx = context.WithoutCancel(ctx)
	if h.HasAnother(runnerID) {
		return
	}
	h.exits.Reconcile(ctx, runnerID)
}
