package retrier

import (
	"context"
	"fmt"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type retrying struct {
	deps Deps
}

func New(
	deps Deps,
) Retrier {
	return &retrying{deps: deps}
}

func (o *retrying) Retry(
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
	if modelrecord.StateOf(record) != modelrecord.StateFailed {
		return modelrecord.Record{}, fmt.Errorf("thread: retry %s: %w", id, modelrecord.ErrNotFailed)
	}
	pending, err := o.deps.Records.Apply(ctx, Pending{ThreadID: id})
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: retry %s: %w", id, err)
	}
	return pending, nil
}
