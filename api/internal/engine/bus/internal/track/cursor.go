package track

import (
	"context"
	"log/slog"
)

type Cursor struct {
	name     string
	progress *progress
	store    Store
}

func New(
	name string,
	from map[string]int64,
	store Store,
) *Cursor {
	return &Cursor{name: name, progress: newProgress(from), store: store}
}

func (t *Cursor) Submit(
	source string,
	seq int64,
) {
	t.progress.submit(source, seq)
}

func (t *Cursor) Settle(
	ctx context.Context,
	source string,
	seq int64,
) {
	if cursor, moved := t.progress.settle(source, seq); moved {
		t.persist(ctx, source, cursor)
	}
}

func (t *Cursor) Skip(
	ctx context.Context,
	source string,
	next int64,
) {
	if cursor, moved := t.progress.skip(source, next); moved {
		t.persist(ctx, source, cursor)
	}
}

func (t *Cursor) persist(
	ctx context.Context,
	source string,
	seq int64,
) {
	if err := t.store.Advance(ctx, t.name, source, seq); err != nil {
		slog.ErrorContext(ctx, "bus: advance cursor", "subscriber", t.name, "source", source, "err", err)
	}
}
