package start

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func (o *Starter) Start(
	ctx context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	record, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return threadrecord.Record{}, err
	}
	if state.Of(record) == state.Ready {
		return record, nil
	}
	if state.Of(record) != state.Pending {
		return threadrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, fault.ErrNotPending)
	}
	ready, err := o.deps.Records.Apply(ctx, Ready{ThreadID: id})
	if err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, err)
	}
	if ready.Prompt == "" {
		return ready, nil
	}
	if err := o.deps.Prompts.Deliver(ctx, id, ready.Prompt); err != nil {
		return o.failDelivery(ctx, id, err)
	}
	return ready, nil
}

func (o *Starter) failDelivery(
	ctx context.Context,
	id string,
	cause error,
) (
	threadrecord.Record,
	error,
) {
	if _, err := o.deps.Failer.Fail(ctx, id, problem.Of(cause).Message); err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, err)
	}
	return threadrecord.Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, cause)
}
