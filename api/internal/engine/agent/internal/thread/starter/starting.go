package starter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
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
	if modelrecord.StateOf(record) != modelrecord.StatePending {
		return refused(id, record)
	}
	ready, err := o.records.Apply(ctx, Ready{ThreadID: id})
	if err != nil {
		return o.overtaken(ctx, id, err)
	}
	if ready.Prompt == "" {
		return ready, nil
	}
	if err := o.prompts.Deliver(sentByCreator(ctx, ready), id, ready.Prompt); err != nil {
		return o.failDelivery(ctx, id, err)
	}
	return ready, nil
}

func sentByCreator(
	ctx context.Context,
	record modelrecord.Record,
) context.Context {
	if record.CreatedBy == "" {
		return ctx
	}
	return submission.WithSender(ctx, background.AuthorExtension)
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
