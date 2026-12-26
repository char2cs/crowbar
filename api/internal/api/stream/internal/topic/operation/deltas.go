package operation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type deltas struct {
	source     *Source
	operations Reader
}

func NewDeltas(
	source *Source,
	operations Reader,
) join.Deltas {
	return &deltas{source: source, operations: operations}
}

func (o *deltas) Deltas(
	ctx context.Context,
	_ subscription.Scope,
	fact event.Fact,
) (
	deltas []topic.Delta,
	err error,
) {
	if fact.Name != event.OperationLapsed && fact.Name != event.OperationChanged {
		return nil, nil
	}
	held, err := o.operations.Get(ctx, fact.Target)
	if err != nil {
		return nil, fmt.Errorf("stream: operation %s: %w", fact.Target, err)
	}
	delta, err := o.source.Upserted(*held)
	if err != nil {
		return nil, err
	}
	return []topic.Delta{delta}, nil
}
