package thread

import (
	"context"
	"fmt"
)

func (t *Thread) Fail(
	ctx context.Context,
	id string,
	reason string,
) (
	Record,
	error,
) {
	record, err := t.deps.Records.Get(ctx, id)
	if err != nil {
		return Record{}, err
	}
	if stateOf(record) == StateFailed {
		return record, nil
	}
	failed, err := t.deps.Records.Apply(ctx, FailMark{ThreadID: id, Reason: reason})
	if err != nil {
		return Record{}, fmt.Errorf("thread: fail %s: %w", id, err)
	}
	return failed, nil
}
