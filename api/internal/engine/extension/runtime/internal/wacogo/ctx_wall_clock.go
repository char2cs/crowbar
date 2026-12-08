package wacogo

import "context"

type ctxWallClock struct{ resolve func(context.Context) Imports }

func (dispatch ctxWallClock) Now(
	ctx context.Context,
) (
	result WallClockDatetime,
	err error,
) {
	return dispatch.resolve(ctx).WallClock.Now(ctx)
}

func (dispatch ctxWallClock) Resolution(
	ctx context.Context,
) (
	result WallClockDatetime,
	err error,
) {
	return dispatch.resolve(ctx).WallClock.Resolution(ctx)
}
