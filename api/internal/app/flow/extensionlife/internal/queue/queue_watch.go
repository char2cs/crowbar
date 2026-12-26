package queue

import (
	"context"
	"fmt"
)

const watchFailure = "extensionlife: watch queue: %w"

func (q *queue) Open(
	ctx context.Context,
) (
	follow func(report func(error)),
) {
	arrivals, err := q.arrivals(ctx)
	if err != nil {
		return func(report func(error)) {
			report(fmt.Errorf(watchFailure, err))
			q.drainReporting(ctx, report)
		}
	}
	return func(report func(error)) {
		q.drainReporting(ctx, report)
		for q.awaitChange(ctx, arrivals) {
			q.drainReporting(ctx, report)
		}
	}
}

func (q *queue) arrivals(
	ctx context.Context,
) (
	signals <-chan struct{},
	err error,
) {
	dir, err := q.files.Folder()
	if err != nil {
		return nil, err
	}
	return q.changes.Arrivals(ctx, dir)
}

func (q *queue) drainReporting(
	ctx context.Context,
	report func(error),
) {
	if err := q.Drain(ctx); err != nil {
		report(err)
	}
}

func (q *queue) awaitChange(
	ctx context.Context,
	changes <-chan struct{},
) bool {
	select {
	case <-ctx.Done():
		return false
	case _, open := <-changes:
		return open
	}
}
