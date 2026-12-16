package agent

import (
	"context"
	"fmt"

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
	record.PermissionLevel, err = f.defaults.Get(ctx)
	if err != nil {
		return thread.Record{}, fmt.Errorf("agent: followed permission level: thread %s: %w", id, err)
	}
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
