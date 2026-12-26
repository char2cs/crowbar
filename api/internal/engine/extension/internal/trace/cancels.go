package trace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type Cancels interface {
	Scope(ctx context.Context) (scoped context.Context, done func())
	Fail(trace trace.ID, cause error) (found bool)
}
