package trace

import (
	"context"

	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"
)

func With(
	ctx context.Context,
	id domaintrace.ID,
) (
	traced context.Context,
) {
	return context.WithValue(ctx, key{}, id)
}

func Of(
	ctx context.Context,
) (
	id domaintrace.ID,
	found bool,
) {
	id, found = ctx.Value(key{}).(domaintrace.ID)
	return id, found
}
