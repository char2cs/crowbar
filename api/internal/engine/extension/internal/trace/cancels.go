package trace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Cancels interface {
	Scope(ctx context.Context) (scoped context.Context, done func())
	Fail(trace domain.TraceID, cause error) (found bool)
}

func NewCancels() Cancels {
	return &registry{pending: map[domain.TraceID]map[int]context.CancelCauseFunc{}}
}
