package trace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func With(
	ctx context.Context,
	trace domain.TraceID,
) (
	traced context.Context,
) {
	return context.WithValue(ctx, key{}, trace)
}

func Of(
	ctx context.Context,
) (
	trace domain.TraceID,
	found bool,
) {
	trace, found = ctx.Value(key{}).(domain.TraceID)
	return trace, found
}
