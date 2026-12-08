package wacogo

import "context"

type ctxRandom struct{ resolve func(context.Context) Imports }

func (dispatch ctxRandom) GetRandomBytes(
	ctx context.Context,
	length uint64,
) (
	result []uint8,
	err error,
) {
	return dispatch.resolve(ctx).Random.GetRandomBytes(ctx, length)
}

func (dispatch ctxRandom) GetRandomU64(
	ctx context.Context,
) (
	result uint64,
	err error,
) {
	return dispatch.resolve(ctx).Random.GetRandomU64(ctx)
}
