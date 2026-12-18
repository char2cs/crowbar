package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/projection"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/upcast"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	shards     = 8
	queueDepth = 1000
)

type Store struct {
	ax      asynx.Asynx[threadrecord.Record]
	rows    row.Rows
	changes recordChanges
}

func New(
	ctx context.Context,
	db *sql.DB,
	events asynxModels.Store,
	snapshots asynxModels.SnapshotStore,
	emitter port.Emitter,
	parked Parked,
) (
	records *Store,
	err error,
) {
	held, err := row.Open(ctx, db)
	if err != nil {
		return nil, err
	}
	builder := asynx.New[threadrecord.Record]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, QueueDepth: queueDepth}).
		WithSyncProjection(threadrecord.AllEvents, projection.New(held, emitter).Project).
		WithDeliveryErrorHandler(ParkedHandler(parked))
	upcast.RetiredFields(builder)
	ax, err := builder.Build()
	if err != nil {
		return nil, fmt.Errorf("thread: records: build: %w", err)
	}
	records = &Store{ax: ax, rows: held}
	if err := records.heal(ctx, events); err != nil {
		return nil, err
	}
	return records, nil
}

func (r *Store) Apply(
	ctx context.Context,
	command asynxModels.Command[threadrecord.Record],
) (
	applied threadrecord.Record,
	err error,
) {
	evt, err := r.ax.Send(ctx, command)
	if err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: records: %s: %w", command.EventName(), err)
	}
	r.changes.notify(ctx, threadrecord.Change{ThreadID: evt.AggregateID, Record: evt.Aggregate, Version: evt.Version})
	return evt.Aggregate, nil
}

func (r *Store) Subscribe(observer func(context.Context, threadrecord.Change)) {
	r.changes.subscribe(observer)
}

func (r *Store) Forget(
	ctx context.Context,
	id string,
) error {
	gone, err := r.rows.Find(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: records: forget %s: %w", id, err)
	}
	if err := r.ax.Forget(ctx, id); err != nil {
		return fmt.Errorf("thread: records: forget %s: %w", id, notFound(err))
	}
	r.changes.notify(ctx, threadrecord.Change{ThreadID: id, Record: gone, Forgotten: true})
	return nil
}

func (r *Store) Load(
	ctx context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	record, err := r.ax.Get(ctx, id)
	if err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: records: load %q: %w", id, notFound(err))
	}
	return record, nil
}

func (r *Store) Get(
	ctx context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	return r.rows.Find(ctx, id)
}

func (r *Store) Deleted(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return r.rows.Deleted(ctx, id)
}

func (r *Store) List(
	ctx context.Context,
) (
	[]threadrecord.Record,
	error,
) {
	return r.rows.List(ctx, row.SelectAll)
}

func (r *Store) ListBySpace(
	ctx context.Context,
	spaceID string,
) (
	[]threadrecord.Record,
	error,
) {
	return r.rows.List(ctx, row.SelectSpace, spaceID)
}

func (r *Store) Shutdown(
	ctx context.Context,
) error {
	return r.ax.Shutdown(ctx)
}

func notFound(
	err error,
) error {
	if errors.Is(err, asynxModels.ErrNotFound) || errors.Is(err, asynxModels.ErrValidation) {
		return fault.ErrNotFound
	}
	return err
}

func (r *Store) heal(
	ctx context.Context,
	events asynxModels.Store,
) error {
	lister, listable := events.(recordAggregateLister)
	empty, err := r.rows.Empty(ctx)
	if err != nil {
		return err
	}
	needsHeal := listable && empty
	if !needsHeal {
		return nil
	}
	keys, err := lister.AggregateIDs(ctx)
	if err != nil {
		return fmt.Errorf("thread: records: heal: enumerate: %w", err)
	}
	for _, key := range keys {
		if err := r.healOne(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

func (r *Store) healOne(
	ctx context.Context,
	key string,
) error {
	id, ours := strings.CutPrefix(key, threadrecord.EventKeyPrefix)
	if !ours {
		return nil
	}
	record, err := r.ax.Get(ctx, id)
	if errors.Is(err, asynxModels.ErrNotFound) {
		return nil
	}
	if err != nil {
		slog.ErrorContext(ctx, "thread: records: heal skipped an unreplayable thread", "id", id, "err", err)
		return nil
	}
	return r.rows.Put(ctx, record)
}
