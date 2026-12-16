package agent

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type followingRecords struct {
	*thread.RecordStore
	defaults *provider.Level
}

func (f followingRecords) Get(
	ctx context.Context,
	id string,
) (
	record thread.Record,
	err error,
) {
	record, err = f.RecordStore.Get(ctx, id)
	if err != nil || record.PermissionLevelExplicit {
		return record, err
	}
	level, levelErr := f.defaults.Get(ctx)
	if levelErr != nil {
		slog.WarnContext(ctx, "agent: default permission level (keeping the seeded level)", "thread", id, "err", levelErr)
		return record, nil
	}
	record.PermissionLevel = level
	return record, nil
}
