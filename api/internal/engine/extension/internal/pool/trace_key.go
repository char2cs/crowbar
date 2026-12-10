package pool

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type traceKey struct{}

func WithTrace(
	ctx context.Context,
	trace domain.TraceID,
) (
	traced context.Context,
) {
	return context.WithValue(ctx, traceKey{}, trace)
}

func traceOf(
	ctx context.Context,
) (
	trace domain.TraceID,
	found bool,
) {
	trace, found = ctx.Value(traceKey{}).(domain.TraceID)
	return trace, found
}
