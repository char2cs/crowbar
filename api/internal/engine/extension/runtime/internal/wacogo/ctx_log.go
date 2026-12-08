package wacogo

import "context"

type ctxLog struct{ resolve func(context.Context) Imports }

func (dispatch ctxLog) Write(
	ctx context.Context,
	level LogLevel,
	msg string,
) (
	err error,
) {
	return dispatch.resolve(ctx).Log.Write(ctx, level, msg)
}

func (dispatch ctxLog) Status(
	ctx context.Context,
	lines []Tuple2[Tone, string],
) (
	err error,
) {
	return dispatch.resolve(ctx).Log.Status(ctx, lines)
}
