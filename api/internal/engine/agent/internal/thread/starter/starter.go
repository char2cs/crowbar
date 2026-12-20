package starter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Starter struct {
	deps Deps
}

func New(
	deps Deps,
) *Starter {
	return &Starter{deps: deps}
}

func (o *Starter) Start(
	ctx context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	record, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return modelrecord.Record{}, err
	}
	if modelrecord.StateOf(record) == modelrecord.StateReady {
		return record, nil
	}
	if modelrecord.StateOf(record) != modelrecord.StatePending {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, modelrecord.ErrNotPending)
	}
	ready, err := o.deps.Records.Apply(ctx, Ready{ThreadID: id})
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, err)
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
	modelrecord.Record,
	error,
) {
	if _, err := o.deps.Failer.Fail(ctx, id, problem.Of(cause).Message); err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, err)
	}
	return modelrecord.Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, cause)
}
