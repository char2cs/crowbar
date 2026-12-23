package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/recordtable"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
)

const (
	shards     = 8
	workers    = 2
	queueDepth = 1000
)

type Store struct {
	ax      asynx.Asynx[modelrecord.Record]
	records recordtable.Records
	changes changes
}

func New(
	ctx context.Context,
	db *sql.DB,
	events asynxModels.Store,
	snapshots asynxModels.SnapshotStore,
	emitter event.Emitter,
	parked Parked,
	folders projection.Folders,
) (
	records *Store,
	err error,
) {
	held, err := recordtable.Open(ctx, db)
	if err != nil {
		return nil, err
	}
	builder := asynx.New[modelrecord.Record]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, WorkersPerShard: workers, QueueDepth: queueDepth}).
		WithSyncProjection(modelrecord.AllEvents, projection.New(held, emitter, folders).Project).
		WithDeliveryErrorHandler(ParkedHandler(parked))
	RetiredFields(builder)
	ax, err := builder.Build()
	if err != nil {
		return nil, fmt.Errorf("thread: records: build: %w", err)
	}
	stored := &Store{ax: ax, records: held}
	if err := stored.heal(ctx, events); err != nil {
		return nil, err
	}
	return stored, nil
}
