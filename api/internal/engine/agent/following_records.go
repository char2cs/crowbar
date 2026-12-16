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
	thread.Record,
	error,
) {
	record, err := f.records.Get(ctx, id)
	if err != nil || record.PermissionLevelExplicit {
		return record, err
	}
	record.PermissionLevel = f.followedLevel(ctx, record)
	return record, nil
}

func (f followingRecords) followedLevel(
	ctx context.Context,
	record thread.Record,
) string {
	level, err := f.defaults.Get(ctx)
	if err != nil {
		slog.WarnContext(ctx, "agent: default permission level (keeping the seeded level)", "thread", record.ID, "err", err)
		return record.PermissionLevel
	}
	return level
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
