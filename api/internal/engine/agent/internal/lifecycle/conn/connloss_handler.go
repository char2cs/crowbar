package conn

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type ConnlossHandler interface {
	Lost(
		ctx context.Context,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		runnerID string,
	)
}

type connlossHandler struct {
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewConnlossHandler(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) ConnlossHandler {
	return &connlossHandler{conns: conns}
}

func (h *connlossHandler) Lost(
	ctx context.Context,
	conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	runnerID string,
) {
	if ctx.Err() != nil {
		return
	}
	reason := lossReason(conn.Driver)
	slog.WarnContext(context.WithoutCancel(ctx), "lifecycle: api transport: connection lost",
		"runner_id", runnerID, "reason", reason)
	conn.Lose(reason)
	h.conns.Drop(runnerID)
}

func lossReason(
	driver protocol.Conn,
) string {
	if driver != nil && driver.Overflowed() {
		return model.AgentExitTransportOverflow
	}
	return model.AgentExitConnectionLost
}
