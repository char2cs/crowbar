package queue

import "context"

func (q *queue) Open(
	ctx context.Context,
) (
	follow func(report func(error)),
) {
	changes := q.changes.Changes(ctx)
	return func(report func(error)) {
		q.drainReporting(ctx, report)
		for q.awaitChange(ctx, changes) {
			q.drainReporting(ctx, report)
		}
	}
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
