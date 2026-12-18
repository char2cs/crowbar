package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxSpaces struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxSpaces) Get(
	ctx context.Context,
	id string,
) (
	result wit.Result[wit.SpaceInfo, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Spaces.Get(ctx, id)
}

func (dispatch ctxSpaces) List(
	ctx context.Context,
) (
	result []wit.SpaceInfo,
	err error,
) {
	return dispatch.resolve(ctx).Spaces.List(ctx)
}
