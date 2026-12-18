package env

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxWallClock struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxWallClock) Now(
	ctx context.Context,
) (
	result wit.WallClockDatetime,
	err error,
) {
	return dispatch.resolve(ctx).WallClock.Now(ctx)
}

func (dispatch ctxWallClock) Resolution(
	ctx context.Context,
) (
	result wit.WallClockDatetime,
	err error,
) {
	return dispatch.resolve(ctx).WallClock.Resolution(ctx)
}
