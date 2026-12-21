package starter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type starting struct {
	prompts Prompts
	records Records
	failer  Failer
}

func New(
	prompts Prompts,
	records Records,
	failer Failer,
) Starter {
	return &starting{prompts: prompts, records: records, failer: failer}
}

func (o *starting) Start(
	ctx context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	record, err := o.records.Get(ctx, id)
	if err != nil {
		return modelrecord.Record{}, err
	}
	if modelrecord.StateOf(record) == modelrecord.StateReady {
		return record, nil
	}
	if modelrecord.StateOf(record) != modelrecord.StatePending {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, modelrecord.ErrNotPending)
	}
	ready, err := o.records.Apply(ctx, Ready{ThreadID: id})
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, err)
	}
	if ready.Prompt == "" {
		return ready, nil
	}
	if err := o.prompts.Deliver(ctx, id, ready.Prompt); err != nil {
		return o.failDelivery(ctx, id, err)
	}
	return ready, nil
}

func (o *starting) failDelivery(
	ctx context.Context,
	id string,
	cause error,
) (
	modelrecord.Record,
	error,
) {
	if _, err := o.failer.Fail(ctx, id, problem.Of(cause).Message); err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, err)
	}
	return modelrecord.Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, cause)
}
