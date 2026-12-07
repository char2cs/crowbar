package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/char2cs/asynx"
	asynxstore "github.com/char2cs/asynx/store"
)

const eventKeyPrefix = "events:"

type legacyLog[T any] struct {
	path   string
	upcast func(*asynx.Builder[T])
}

func (l legacyLog[T]) replay(
	ctx context.Context,
	visit func(ctx context.Context, id string, ax asynx.Asynx[T]) error,
) (
	err error,
) {
	if _, statErr := os.Stat(l.path); errors.Is(statErr, fs.ErrNotExist) {
		return nil
	}
	log, err := openLegacyReadLog(l.path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	builder := asynx.New[T]().WithEventStore(log).WithSnapshotStore(asynxstore.NewSnapshots())
	if l.upcast != nil {
		l.upcast(builder)
	}
	ax, err := builder.Build()
	if err != nil {
		return fmt.Errorf("migration: reader for %s: %w", l.path, err)
	}
	defer func() { err = errors.Join(err, ax.Shutdown(ctx)) }()
	keys, err := log.AggregateIDs(ctx)
	if err != nil {
		return err
	}
	for _, key := range keys {
		id, ok := strings.CutPrefix(key, eventKeyPrefix)
		if !ok {
			continue
		}
		if err = visit(ctx, id, ax); err != nil {
			return err
		}
	}
	return nil
}
