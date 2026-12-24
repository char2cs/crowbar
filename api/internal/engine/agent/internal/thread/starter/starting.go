package starter

import (
	"context"
	"errors"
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
		return record, fmt.Errorf("thread: start %s: %w", id, modelrecord.ErrStarted)
	}
	if modelrecord.StateOf(record) != modelrecord.StatePending {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, modelrecord.ErrNotPending)
	}
	ready, err := o.records.Apply(ctx, Ready{ThreadID: id})
	if errors.Is(err, modelrecord.ErrStarted) {
		return o.startedElsewhere(ctx, id, err)
	}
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

func (o *starting) startedElsewhere(
	ctx context.Context,
	id string,
	cause error,
) (
	modelrecord.Record,
	error,
) {
	current, err := o.records.Get(ctx, id)
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, err)
	}
	return current, fmt.Errorf("thread: start %s: %w", id, cause)
}

func (o *starting) failDelivery(
	ctx context.Context,
	id string,
	cause error,
) (
	modelrecord.Record,
	error,
) {
	failed, err := o.failer.Fail(ctx, id, problem.Of(cause).Message)
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: deliver: %w", id, err)
	}
	return failed, fmt.Errorf("thread: start %s: deliver: %w", id, cause)
}
