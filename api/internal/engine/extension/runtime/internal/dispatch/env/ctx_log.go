package env

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxLog struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxLog) Write(
	ctx context.Context,
	level witlog.Level,
	msg string,
) (
	err error,
) {
	return dispatch.resolve(ctx).Log.Write(ctx, level, msg)
}

func (dispatch ctxLog) Status(
	ctx context.Context,
	lines []witabi.Tuple2[wittypes.Tone, string],
) (
	err error,
) {
	return dispatch.resolve(ctx).Log.Status(ctx, lines)
}

func (dispatch ctxLog) Facts(
	ctx context.Context,
	title string,
	rows []witlog.Fact,
) (
	err error,
) {
	return dispatch.resolve(ctx).Log.Facts(ctx, title, rows)
}
