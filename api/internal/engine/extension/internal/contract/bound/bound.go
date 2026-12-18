package bound

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func Bind(
	ctx context.Context,
	built model.Context,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, contextBoundKey{}, built)
}

const noCallContext = "the call has no context"

func Required(
	ctx context.Context,
) (
	built model.Context,
	err error,
) {
	built, found := Bound(ctx)
	if !found {
		return model.Context{}, fault.Failed{Reason: noCallContext}
	}
	return built, nil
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
