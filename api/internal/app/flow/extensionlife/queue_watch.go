package extensionlife

import (
	"context"
	"errors"
)

func (q *Queue) Watch(
	ctx context.Context,
) error {
	changes := q.changes.Changes(ctx)
	var failures []error
	for q.awaitChange(ctx, changes) {
		failures = append(failures, q.Drain(ctx))
	}
	return errors.Join(failures...)
}

func (q *Queue) awaitChange(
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
