package env

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witwallclock "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/wallclock"
)

type ctxWallClock struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxWallClock) Now(
	ctx context.Context,
) (
	result witwallclock.Datetime,
	err error,
) {
	return dispatch.resolve(ctx).WallClock.Now(ctx)
}

func (dispatch ctxWallClock) Resolution(
	ctx context.Context,
) (
	result witwallclock.Datetime,
	err error,
) {
	return dispatch.resolve(ctx).WallClock.Resolution(ctx)
}
