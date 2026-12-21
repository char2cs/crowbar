package agent

import (
	"context"
	"log/slog"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type resumeSettler struct {
	ledger port.Ledger
}

func (r resumeSettler) Settle(
	ctx context.Context,
	threadID string,
	decide func(modelledger.State) ([]modelledger.Row, error),
) {
	ctx = context.WithoutCancel(ctx)
	if _, _, err := r.ledger.Do(ctx, threadID, decide); err != nil {
		slog.ErrorContext(ctx, "agent: settle pending prompt", "thread_id", threadID, "err", err)
	}
}
