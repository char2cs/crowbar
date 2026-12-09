package lifecycle

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type ConnlossHandler struct {
	conns *RunnerConns
}

func NewConnlossHandler(
	conns *RunnerConns,
) *ConnlossHandler {
	return &ConnlossHandler{conns: conns}
}

func (h *ConnlossHandler) Lost(
	ctx context.Context,
	conn *RunnerConn,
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
	driver *protocol.APIConn,
) string {
	if driver != nil && driver.Overflowed() {
		return model.AgentExitTransportOverflow
	}
	return model.AgentExitConnectionLost
}
