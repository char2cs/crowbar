package thread

import (
	"context"
	"fmt"
)

func (t *Thread) Retry(
	ctx context.Context,
	id string,
) (
	Record,
	error,
) {
	record, err := t.deps.Records.Get(ctx, id)
	if err != nil {
		return Record{}, err
	}
	if stateOf(record) != StateFailed {
		return Record{}, fmt.Errorf("thread: retry %s: %w", id, ErrNotFailed)
	}
	pending, err := t.deps.Records.Apply(ctx, RetryPending{ThreadID: id})
	if err != nil {
		return Record{}, fmt.Errorf("thread: retry %s: %w", id, err)
	}
	return pending, nil
}
