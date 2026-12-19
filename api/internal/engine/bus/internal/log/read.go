package log

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/page"
)

func (l *Log) Read(
	ctx context.Context,
	query page.Query,
) (
	batch page.Batch,
	err error,
) {
	facts, err := l.store.ReadFrom(ctx, query.Source, query.After, query.Limit)
	if errors.Is(err, journal.ErrBehindRetention) {
		return l.resync(ctx, query.Source, query.After)
	}
	if err != nil {
		return page.Batch{}, fmt.Errorf("log: read: %s: %w", query.Source, err)
	}
	batch.Next = query.After
	for _, fact := range facts {
		batch.Next = fact.Seq
		if query.Filter == nil || query.Filter(fact) {
			batch.Facts = append(batch.Facts, fact)
		}
	}
	return batch, nil
}

func (l *Log) resync(
	ctx context.Context,
	source string,
	after int64,
) (
	batch page.Batch,
	err error,
) {
	ids, err := l.spaces.Open(ctx)
	if err != nil {
		return page.Batch{}, fmt.Errorf("log: resync: %s: spaces: %w", source, err)
	}
	head, err := l.head(ctx, source, after)
	if err != nil {
		return page.Batch{}, fmt.Errorf("log: resync: %s: head: %w", source, err)
	}
	for _, id := range ids {
		batch.Resync = append(batch.Resync, page.Marker{Source: source, Space: id})
	}
	batch.Next = head
	return batch, nil
}
