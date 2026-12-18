package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxEvents struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxEvents) Emit(
	ctx context.Context,
	name string,
	payload string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Events.Emit(ctx, name, payload)
}
