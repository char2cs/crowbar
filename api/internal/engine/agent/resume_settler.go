package agent

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type resumeSettler struct {
	ledger port.Ledger
}

func (r resumeSettler) Settle(
	ctx context.Context,
	threadID string,
	decide func(transcript.AliasLedgerState) ([]transcript.AliasLedgerRow, error),
) {
	ctx = context.WithoutCancel(ctx)
	if _, _, err := r.ledger.Do(ctx, threadID, decide); err != nil {
		slog.ErrorContext(ctx, "agent: settle pending prompt", "thread_id", threadID, "err", err)
	}
}
