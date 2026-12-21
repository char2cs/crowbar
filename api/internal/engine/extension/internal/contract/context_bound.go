package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func Bind(
	ctx context.Context,
	built model.Context,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, contextBoundKey{}, built)
}

func Bound(
	ctx context.Context,
) (
	built model.Context,
	found bool,
) {
	built, found = ctx.Value(contextBoundKey{}).(model.Context)
	return built, found
}

const NoCallContext = "the call has no context"
