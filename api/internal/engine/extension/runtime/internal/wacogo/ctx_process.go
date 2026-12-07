package wacogo

import "context"

type ctxProcess struct{ resolve func(context.Context) Imports }

func (dispatch ctxProcess) Run(
	ctx context.Context,
	cmd ProcessCommand,
) (
	result Result[ProcessChild, Error],
	err error,
) {
	return dispatch.resolve(ctx).Process.Run(ctx, cmd)
}
