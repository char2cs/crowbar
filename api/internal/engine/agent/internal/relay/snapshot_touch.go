package relay

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
)

type snapshotTouch struct {
	changes *late.Late[store.Changes]
}

func NewSnapshotTouch(
	changes *late.Late[store.Changes],
) progress.Snapshots {
	return snapshotTouch{changes: changes}
}

func (s snapshotTouch) Touch(
	ctx context.Context,
	threadID string,
) {
	changes, err := s.changes.Get()
	if err != nil {
		slog.ErrorContext(ctx, "agent: touch snapshot", "thread", threadID, "err", err)
		return
	}
	changes.Touch(ctx, threadID)
}
