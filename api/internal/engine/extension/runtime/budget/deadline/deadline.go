package deadline

import (
	"context"
	"time"
)

func With(
	ctx context.Context,
	at time.Time,
) context.Context {
	return context.WithValue(ctx, key{}, at)
}

func From(
	ctx context.Context,
) (
	at time.Time,
	found bool,
) {
	at, found = ctx.Value(key{}).(time.Time)
	return at, found
}
