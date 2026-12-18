package env

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxLog struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxLog) Write(
	ctx context.Context,
	level wit.LogLevel,
	msg string,
) (
	err error,
) {
	return dispatch.resolve(ctx).Log.Write(ctx, level, msg)
}

func (dispatch ctxLog) Status(
	ctx context.Context,
	lines []wit.Tuple2[wit.Tone, string],
) (
	err error,
) {
	return dispatch.resolve(ctx).Log.Status(ctx, lines)
}
