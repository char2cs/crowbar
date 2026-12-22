package track

import (
	"context"
	"log/slog"
)

type cursor struct {
	name     string
	progress *progress
	store    Store
}

func New(
	name string,
	from map[string]int64,
	store Store,
) Delivery {
	return &cursor{name: name, progress: newProgress(from), store: store}
}

func (t *cursor) Submit(
	source string,
	seq int64,
) {
	t.progress.submit(source, seq)
}

func (t *cursor) Settle(
	ctx context.Context,
	source string,
	seq int64,
) {
	if next, moved := t.progress.settle(source, seq); moved {
		t.persist(ctx, source, next)
	}
}

func (t *cursor) Skip(
	ctx context.Context,
	source string,
	next int64,
) {
	if reached, moved := t.progress.skip(source, next); moved {
		t.persist(ctx, source, reached)
	}
}

func (t *cursor) persist(
	ctx context.Context,
	source string,
	seq int64,
) {
	if err := t.store.Advance(ctx, t.name, source, seq); err != nil {
		slog.ErrorContext(ctx, "bus: advance cursor", "subscriber", t.name, "source", source, "err", err)
	}
}
