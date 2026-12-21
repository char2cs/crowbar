package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/row"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	shards     = 8
	queueDepth = 1000
)

type Store struct {
	record.Writer
	record.Reader
	record.Lister
	record.Lifecycle
}

func New(
	ctx context.Context,
	db *sql.DB,
	events asynxModels.Store,
	snapshots asynxModels.SnapshotStore,
	emitter port.Emitter,
	parked Parked,
) (
	records Store,
	err error,
) {
	held, err := row.Open(ctx, db)
	if err != nil {
		return Store{}, err
	}
	builder := asynx.New[modelrecord.Record]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, QueueDepth: queueDepth}).
		WithSyncProjection(modelrecord.AllEvents, projection.New(held, emitter).Project).
		WithDeliveryErrorHandler(ParkedHandler(parked))
	RetiredFields(builder)
	ax, err := builder.Build()
	if err != nil {
		return Store{}, fmt.Errorf("thread: records: build: %w", err)
	}
	stored := &storing{ax: ax, rows: held}
	if err := stored.heal(ctx, events); err != nil {
		return Store{}, err
	}
	return Store{Writer: stored, Reader: stored, Lister: stored, Lifecycle: stored}, nil
}
