package agent

import (
	"context"
	"log/slog"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type followingRecords struct {
	records  *thread.RecordStore
	defaults *provider.Level
}

func (f followingRecords) Get(
	ctx context.Context,
	id string,
) (
	record thread.Record,
	err error,
) {
	record, err = f.records.Get(ctx, id)
	if err != nil || record.PermissionLevelExplicit {
		return record, err
	}
	level, levelErr := f.defaults.Get(ctx)
	if levelErr != nil {
		slog.WarnContext(ctx, "agent: default permission level (keeping the seeded level)", "thread", id, "err", levelErr)
		if record.PermissionLevel == "" {
			record.PermissionLevel = "guarded"
		}
		return record, nil
	}
	record.PermissionLevel = level
	return record, nil
}

func (f followingRecords) Apply(
	ctx context.Context,
	command asynxModels.Command[thread.Record],
) (
	thread.Record,
	error,
) {
	return f.records.Apply(ctx, command)
}
