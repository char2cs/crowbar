package retry

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func (o *Retrier) Retry(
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
	if state.Of(record) != state.Failed {
		return threadrecord.Record{}, fmt.Errorf("thread: retry %s: %w", id, fault.ErrNotFailed)
	}
	pending, err := o.deps.Records.Apply(ctx, RetryPending{ThreadID: id})
	if err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: retry %s: %w", id, err)
	}
	return pending, nil
}
