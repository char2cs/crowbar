package system

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxSecret struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxSecret) Get(
	ctx context.Context,
	name string,
) (
	result wit.Result[*string, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Get(ctx, name)
}

func (dispatch ctxSecret) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Set(ctx, name, value)
}

func (dispatch ctxSecret) Delete(
	ctx context.Context,
	name string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Delete(ctx, name)
}
