package pool

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type traceKey struct{}

func WithTrace(
	ctx context.Context,
	traceID trace.ID,
) (
	traced context.Context,
) {
	return context.WithValue(ctx, traceKey{}, traceID)
}

func traceOf(
	ctx context.Context,
) (
	traceID trace.ID,
	found bool,
) {
	traceID, found = ctx.Value(traceKey{}).(trace.ID)
	return traceID, found
}
