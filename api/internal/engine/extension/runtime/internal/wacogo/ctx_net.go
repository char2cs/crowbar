package wacogo

import "context"

type ctxNet struct{ resolve func(context.Context) Imports }

func (dispatch ctxNet) Fetch(
	ctx context.Context,
	req NetRequest,
) (
	result Result[NetResponse, Error],
	err error,
) {
	return dispatch.resolve(ctx).Net.Fetch(ctx, req)
}
