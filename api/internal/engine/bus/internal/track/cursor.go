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

func (c *cursor) Submit(
	source string,
	seq int64,
) {
	c.progress.submit(source, seq)
}

func (c *cursor) Settle(
	ctx context.Context,
	source string,
	seq int64,
) {
	if next, moved := c.progress.settle(source, seq); moved && c.progress.save(source, next) {
		c.persist(ctx, source, next)
	}
}

func (c *cursor) Skip(
	ctx context.Context,
	source string,
	next int64,
) {
	if reached, moved := c.progress.skip(source, next); moved {
		c.persist(ctx, source, reached)
	}
}

func (c *cursor) persist(
	ctx context.Context,
	source string,
	seq int64,
) {
	if err := c.store.Advance(ctx, c.name, source, seq); err != nil {
		slog.ErrorContext(ctx, "bus: advance cursor", "subscriber", c.name, "source", source, "err", err)
	}
}
