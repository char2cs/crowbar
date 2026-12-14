package thread

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	shards     = 8
	queueDepth = 1000
)

type RecordStore struct {
	ax      asynx.Asynx[Record]
	rows    recordRows
	changes recordChanges
}

func NewRecordStore(
	ctx context.Context,
	db *sql.DB,
	events asynxModels.Store,
	snapshots asynxModels.SnapshotStore,
	emitter port.Emitter,
	parked Parked,
) (
	records *RecordStore,
	err error,
) {
	held, err := openRecordRows(ctx, db)
	if err != nil {
		return nil, err
	}
	builder := asynx.New[Record]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, QueueDepth: queueDepth}).
		WithSyncProjection(allEvents, recordProjection{rows: held, emitter: emitter}.project).
		WithDeliveryErrorHandler(ParkedHandler(parked))
	RetiredFields(builder)
	ax, err := builder.Build()
	if err != nil {
		return nil, fmt.Errorf("thread: records: build: %w", err)
	}
	records = &RecordStore{ax: ax, rows: held}
	if err := records.heal(ctx, events); err != nil {
		return nil, err
	}
	return records, nil
}

func (r *RecordStore) Apply(
	ctx context.Context,
	command asynxModels.Command[Record],
) (
	applied Record,
	err error,
) {
	evt, err := r.ax.Send(ctx, command)
	if err != nil {
		return Record{}, fmt.Errorf("thread: records: %s: %w", command.EventName(), err)
	}
	r.changes.notify(ctx, Change{ThreadID: evt.AggregateID, Record: evt.Aggregate, Version: evt.Version})
	return evt.Aggregate, nil
}

func (r *RecordStore) Subscribe(observer func(context.Context, Change)) {
	r.changes.subscribe(observer)
}

func (r *RecordStore) Forget(
	ctx context.Context,
	id string,
) error {
	gone, err := r.rows.find(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: records: forget %s: %w", id, err)
	}
	if err := r.ax.Forget(ctx, id); err != nil {
		return fmt.Errorf("thread: records: forget %s: %w", id, notFound(err))
	}
	r.changes.notify(ctx, Change{ThreadID: id, Record: gone, Forgotten: true})
	return nil
}

func (r *RecordStore) Load(
	ctx context.Context,
	id string,
) (
	Record,
	error,
) {
	record, err := r.ax.Get(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("thread: records: load %q: %w", id, notFound(err))
	}
	return record, nil
}

func (r *RecordStore) Get(
	ctx context.Context,
	id string,
) (
	Record,
	error,
) {
	return r.rows.find(ctx, id)
}

func (r *RecordStore) Deleted(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return r.rows.deleted(ctx, id)
}

func (r *RecordStore) List(
	ctx context.Context,
) (
	[]Record,
	error,
) {
	return r.rows.list(ctx, selectAll)
}

func (r *RecordStore) ListBySpace(
	ctx context.Context,
	spaceID string,
) (
	[]Record,
	error,
) {
	return r.rows.list(ctx, selectSpace, spaceID)
}

func (r *RecordStore) Shutdown(
	ctx context.Context,
) error {
	return r.ax.Shutdown(ctx)
}

func notFound(
	err error,
) error {
	if errors.Is(err, asynxModels.ErrNotFound) || errors.Is(err, asynxModels.ErrValidation) {
		return ErrNotFound
	}
	return err
}

func (r *RecordStore) heal(
	ctx context.Context,
	events asynxModels.Store,
) error {
	lister, listable := events.(recordAggregateLister)
	empty, err := r.rows.empty(ctx)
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

func (r *RecordStore) healOne(
	ctx context.Context,
	key string,
) error {
	id, ours := strings.CutPrefix(key, eventKeyPrefix)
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
	return r.rows.save(ctx, r.rows.db, record)
}
