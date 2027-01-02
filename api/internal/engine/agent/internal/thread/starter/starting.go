package starter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/prompt"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type starting struct {
	prompts Prompts
	records Records
	failer  Failer
	wake    func(ctx context.Context, threadID string)
}

func New(
	prompts Prompts,
	records Records,
	failer Failer,
	wake func(ctx context.Context, threadID string),
) Starter {
	return &starting{prompts: prompts, records: records, failer: failer, wake: wake}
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
	if modelrecord.StateOf(record) != modelrecord.StatePending {
		return refused(id, record)
	}
	ready, err := o.records.Apply(ctx, Ready{ThreadID: id})
	if err != nil {
		return o.overtaken(ctx, id, err)
	}
	defer o.wake(ctx, id)
	if ready.Prompt == "" {
		return ready, nil
	}
	if ready.CreatedBy == "" {
		ctx = prompt.WithPerson(ctx)
	}
	if err := o.prompts.Deliver(ctx, id, ready.PromptID, ready.Prompt); err != nil {
		return o.failDelivery(ctx, id, err)
	}
	return ready, nil
}

func (o *starting) overtaken(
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
	if modelrecord.StateOf(current) == modelrecord.StatePending {
		return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, cause)
	}
	return refused(id, current)
}

func refused(
	id string,
	current modelrecord.Record,
) (
	modelrecord.Record,
	error,
) {
	switch modelrecord.StateOf(current) {
	case modelrecord.StateReady:
		return current, fmt.Errorf("thread: start %s: %w", id, modelrecord.ErrStarted)
	case modelrecord.StateFailed:
		return current, fmt.Errorf("thread: start %s: %w", id, problem.New(problem.Conflict, current.Reason))
	}
	return modelrecord.Record{}, fmt.Errorf("thread: start %s: %w", id, modelrecord.ErrNotPending)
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
