package staged

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func (s *selecting) divide(
	ctx context.Context,
	threadID string,
	kind string,
	detail string,
) {
	row, err := ledger.NewRow(ledger.KindMarker, "", "", session.Marker{Kind: kind, Detail: detail})
	if err == nil {
		_, _, err = s.deps.Ledger.Append(context.WithoutCancel(ctx), threadID, row)
	}
	if err != nil {
		slog.WarnContext(ctx, "prompt: record divider (best-effort, continuing)", "thread_id", threadID, "kind", kind, "err", err)
	}
}
