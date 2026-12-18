package bus

import (
	"context"
	"log/slog"
)

type cursorStore interface {
	Advance(ctx context.Context, subscriber string, source string, seq int64) error
}

type tracker interface {
	submit(source string, seq int64)
	settle(ctx context.Context, source string, seq int64)
	skip(ctx context.Context, source string, next int64)
}

type noTracker struct{}

func (noTracker) submit(string, int64) {}

func (noTracker) settle(context.Context, string, int64) {}

func (noTracker) skip(context.Context, string, int64) {}

type cursorTracker struct {
	name     string
	progress *progress
	store    cursorStore
}

func newCursorTracker(
	name string,
	from map[string]int64,
	store cursorStore,
) *cursorTracker {
	return &cursorTracker{name: name, progress: newProgress(from), store: store}
}

func (t *cursorTracker) submit(
	source string,
	seq int64,
) {
	t.progress.submit(source, seq)
}

func (t *cursorTracker) settle(
	ctx context.Context,
	source string,
	seq int64,
) {
	if cursor, moved := t.progress.settle(source, seq); moved {
		t.persist(ctx, source, cursor)
	}
}

func (t *cursorTracker) skip(
	ctx context.Context,
	source string,
	next int64,
) {
	if cursor, moved := t.progress.skip(source, next); moved {
		t.persist(ctx, source, cursor)
	}
}

func (t *cursorTracker) persist(
	ctx context.Context,
	source string,
	seq int64,
) {
	if err := t.store.Advance(ctx, t.name, source, seq); err != nil {
		slog.ErrorContext(ctx, "bus: advance cursor", "subscriber", t.name, "source", source, "err", err)
	}
}
