package failer

import (
	"context"
	"fmt"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Failer struct {
	deps Deps
}

func New(
	deps Deps,
) *Failer {
	return &Failer{deps: deps}
}

func (o *Failer) Fail(
	ctx context.Context,
	id string,
	reason string,
) (
	modelrecord.Record,
	error,
) {
	record, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return modelrecord.Record{}, err
	}
	if modelrecord.StateOf(record) == modelrecord.StateFailed {
		return record, nil
	}
	failed, err := o.deps.Records.Apply(ctx, Mark{ThreadID: id, Reason: reason})
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: fail %s: %w", id, err)
	}
	return failed, nil
}
