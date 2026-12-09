package lifecycle

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type RunnerDivider struct {
	store port.Ledger
}

func NewRunnerDivider(
	store port.Ledger,
) *RunnerDivider {
	return &RunnerDivider{store: store}
}

func (d *RunnerDivider) Divide(
	ctx context.Context,
	threadID string,
	kind string,
	detail string,
) {
	row, err := transcript.LedgerNewRow(transcript.LedgerKindMarker, "", "", transcript.AliasLedgerMarker{Kind: kind, Detail: detail})
	if err == nil {
		_, _, err = d.store.Append(context.WithoutCancel(ctx), threadID, row)
	}
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: record divider (best-effort, continuing)",
			"thread_id", threadID, "kind", kind, "err", err)
	}
}
