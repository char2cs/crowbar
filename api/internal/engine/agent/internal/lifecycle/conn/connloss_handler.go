package conn

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type ConnlossHandler struct {
	Conns *live.RunnerConns
}

func NewConnlossHandler(
	conns *live.RunnerConns,
) *ConnlossHandler {
	return &ConnlossHandler{Conns: conns}
}

func (h *ConnlossHandler) Lost(
	ctx context.Context,
	conn *live.RunnerConn,
	runnerID string,
) {
	if ctx.Err() != nil {
		return
	}
	reason := lossReason(conn.Driver)
	slog.WarnContext(context.WithoutCancel(ctx), "lifecycle: api transport: connection lost",
		"runner_id", runnerID, "reason", reason)
	conn.Lose(reason)
	h.Conns.Drop(runnerID)
}

func lossReason(
	driver *protocol.APIConn,
) string {
	if driver != nil && driver.Overflowed() {
		return model.AgentExitTransportOverflow
	}
	return model.AgentExitConnectionLost
}
