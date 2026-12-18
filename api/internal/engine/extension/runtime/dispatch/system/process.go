package system

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxProcess struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxProcess) Run(
	ctx context.Context,
	cmd wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Process.Run(ctx, cmd)
}
