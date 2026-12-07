package wacogo

import "context"

type ctxEvents struct{ resolve func(context.Context) Imports }

func (dispatch ctxEvents) Emit(
	ctx context.Context,
	name string,
	payload string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Events.Emit(ctx, name, payload)
}
