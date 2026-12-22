package queue

import (
	"context"
	"errors"
)

func (q *queue) Open(
	ctx context.Context,
) (
	follow func() error,
) {
	changes := q.changes.Changes(ctx)
	first := q.Drain(ctx)
	return func() error {
		failures := []error{first}
		for q.awaitChange(ctx, changes) {
			failures = append(failures, q.Drain(ctx))
		}
		return errors.Join(failures...)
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
