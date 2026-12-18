package workdir

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type RunnerDivider struct {
	Store port.Ledger
}

func NewRunnerDivider(
	store port.Ledger,
) *RunnerDivider {
	return &RunnerDivider{Store: store}
}

func (d *RunnerDivider) Divide(
	ctx context.Context,
	threadID string,
	kind string,
	detail string,
) {
	row, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: kind, Detail: detail})
	if err == nil {
		_, _, err = d.Store.Append(context.WithoutCancel(ctx), threadID, row)
	}
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: record divider (best-effort, continuing)",
			"thread_id", threadID, "kind", kind, "err", err)
	}
}
