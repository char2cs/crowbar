package operation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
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
	_ scope.Scope,
	fact event.Fact,
) (
	deltas []read.Delta,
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
	return []read.Delta{delta}, nil
}
