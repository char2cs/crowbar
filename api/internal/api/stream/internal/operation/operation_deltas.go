package operation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type OperationDeltas struct {
	source     *SourceOperations
	operations SourceOperationsReader
}

func NewOperationDeltas(
	source *SourceOperations,
	operations SourceOperationsReader,
) *OperationDeltas {
	return &OperationDeltas{source: source, operations: operations}
}

func (o *OperationDeltas) Deltas(
	ctx context.Context,
	_ scope.Scope,
	fact event.Fact,
) (
	deltas []read.ReadDelta,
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
	return []read.ReadDelta{delta}, nil
}
