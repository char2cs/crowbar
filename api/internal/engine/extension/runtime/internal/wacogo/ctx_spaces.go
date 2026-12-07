package wacogo

import "context"

type ctxSpaces struct{ resolve func(context.Context) Imports }

func (dispatch ctxSpaces) Get(
	ctx context.Context,
	id string,
) (
	result Result[SpaceInfo, Error],
	err error,
) {
	return dispatch.resolve(ctx).Spaces.Get(ctx, id)
}

func (dispatch ctxSpaces) List(
	ctx context.Context,
) (
	result []SpaceInfo,
	err error,
) {
	return dispatch.resolve(ctx).Spaces.List(ctx)
}
