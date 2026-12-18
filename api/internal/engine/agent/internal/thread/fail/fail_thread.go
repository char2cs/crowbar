package fail

import (
	"context"
	"fmt"

	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func (o *Failer) Fail(
	ctx context.Context,
	id string,
	reason string,
) (
	threadrecord.Record,
	error,
) {
	record, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return threadrecord.Record{}, err
	}
	if state.Of(record) == state.Failed {
		return record, nil
	}
	failed, err := o.deps.Records.Apply(ctx, Mark{ThreadID: id, Reason: reason})
	if err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: fail %s: %w", id, err)
	}
	return failed, nil
}
