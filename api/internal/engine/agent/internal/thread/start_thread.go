package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (t *Thread) Start(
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
	if stateOf(record) == StateReady {
		return record, nil
	}
	if stateOf(record) != StatePending {
		return Record{}, fmt.Errorf("thread: start %s: %w", id, ErrNotPending)
	}
	ready, err := t.deps.Records.Apply(ctx, StartReady{ThreadID: id})
	if err != nil {
		return Record{}, fmt.Errorf("thread: start %s: %w", id, err)
	}
	if ready.Prompt == "" {
		return ready, nil
	}
	if err := t.deps.Prompts.Deliver(ctx, id, ready.Prompt); err != nil {
		return t.failDelivery(ctx, id, err)
	}
	return ready, nil
}

func (t *Thread) failDelivery(
	ctx context.Context,
	id string,
	cause error,
) (
	Record,
	error,
) {
	if _, err := t.Fail(ctx, id, problem.Of(cause).Message); err != nil {
		return Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, err)
	}
	return Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, cause)
}
