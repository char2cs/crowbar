package wacogo

import "context"

type ctxSecret struct{ resolve func(context.Context) Imports }

func (dispatch ctxSecret) Get(
	ctx context.Context,
	name string,
) (
	result Result[*string, Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Get(ctx, name)
}

func (dispatch ctxSecret) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Set(ctx, name, value)
}

func (dispatch ctxSecret) Delete(
	ctx context.Context,
	name string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Delete(ctx, name)
}
