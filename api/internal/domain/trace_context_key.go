package domain

import "context"

type traceContextKey struct{}

func WithTraceID(
	ctx context.Context,
	id TraceID,
) (
	traced context.Context,
) {
	return context.WithValue(ctx, traceContextKey{}, id)
}

func TraceIDFrom(
	ctx context.Context,
) (
	id TraceID,
	found bool,
) {
	id, found = ctx.Value(traceContextKey{}).(TraceID)
	return id, found
}
