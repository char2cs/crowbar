package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/row"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"
)

type storing struct {
	ax      asynx.Asynx[modelrecord.Record]
	rows    row.Table
	changes changes
}

func (r *storing) Apply(
	ctx context.Context,
	command asynxModels.Command[modelrecord.Record],
) (
	applied modelrecord.Record,
	err error,
) {
	evt, err := r.ax.Send(ctx, command)
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: records: %s: %w", command.EventName(), err)
	}
	r.changes.notify(ctx, modelrecord.Change{ThreadID: evt.AggregateID, Record: evt.Aggregate, Version: evt.Version})
	return evt.Aggregate, nil
}

func (r *storing) Subscribe(observer func(context.Context, modelrecord.Change)) {
	r.changes.subscribe(observer)
}

func (r *storing) Forget(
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
	r.changes.notify(ctx, modelrecord.Change{ThreadID: id, Record: gone, Forgotten: true})
	return nil
}

func (r *storing) Load(
	ctx context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	record, err := r.ax.Get(ctx, id)
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: records: load %q: %w", id, notFound(err))
	}
	return record, nil
}

func (r *storing) Get(
	ctx context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	return r.rows.Find(ctx, id)
}

func (r *storing) Deleted(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return r.rows.Deleted(ctx, id)
}

func (r *storing) List(
	ctx context.Context,
) (
	[]modelrecord.Record,
	error,
) {
	return r.rows.List(ctx)
}

func (r *storing) ListBySpace(
	ctx context.Context,
	spaceID string,
) (
	[]modelrecord.Record,
	error,
) {
	return r.rows.ListBySpace(ctx, spaceID)
}

func (r *storing) Shutdown(
	ctx context.Context,
) error {
	return r.ax.Shutdown(ctx)
}

func notFound(
	err error,
) error {
	if errors.Is(err, asynxModels.ErrNotFound) || errors.Is(err, asynxModels.ErrValidation) {
		return modelrecord.ErrNotFound
	}
	return err
}

func (r *storing) heal(
	ctx context.Context,
	events asynxModels.Store,
) error {
	aggregates, listable := events.(lister)
	empty, err := r.rows.Empty(ctx)
	if err != nil {
		return err
	}
	needsHeal := listable && empty
	if !needsHeal {
		return nil
	}
	keys, err := aggregates.AggregateIDs(ctx)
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

func (r *storing) healOne(
	ctx context.Context,
	key string,
) error {
	id, ours := strings.CutPrefix(key, modelrecord.EventKeyPrefix)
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
