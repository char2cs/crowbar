package system

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxNet struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxNet) Fetch(
	ctx context.Context,
	req wit.NetRequest,
) (
	result wit.Result[wit.NetResponse, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Net.Fetch(ctx, req)
}
