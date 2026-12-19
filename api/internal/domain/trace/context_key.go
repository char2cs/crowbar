package trace

import "context"

type contextKey struct{}

func WithID(
	ctx context.Context,
	id ID,
) (
	traced context.Context,
) {
	return context.WithValue(ctx, contextKey{}, id)
}

func IDFrom(
	ctx context.Context,
) (
	id ID,
	found bool,
) {
	id, found = ctx.Value(contextKey{}).(ID)
	return id, found
}
