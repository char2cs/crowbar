package wacogo

import "context"

type ctxSettings struct{ resolve func(context.Context) Imports }

func (dispatch ctxSettings) Get(
	ctx context.Context,
	key string,
) (
	result *string,
	err error,
) {
	return dispatch.resolve(ctx).Settings.Get(ctx, key)
}
