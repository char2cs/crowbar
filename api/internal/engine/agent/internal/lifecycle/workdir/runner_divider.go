package workdir

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type RunnerDivider interface {
	Divide(
		ctx context.Context,
		threadID string,
		kind string,
		detail string,
	)
}

type runnerDivider struct {
	store port.Ledger
}

func NewRunnerDivider(
	store port.Ledger,
) RunnerDivider {
	return &runnerDivider{store: store}
}

func (d *runnerDivider) Divide(
	ctx context.Context,
	threadID string,
	kind string,
	detail string,
) {
	row, err := ledger.NewRow(ledger.KindMarker, "", "", session.Marker{Kind: kind, Detail: detail})
	if err == nil {
		_, _, err = d.store.Append(context.WithoutCancel(ctx), threadID, row)
	}
	if err != nil {
		slog.WarnContext(ctx, "lifecycle: record divider (best-effort, continuing)",
			"thread_id", threadID, "kind", kind, "err", err)
	}
}
