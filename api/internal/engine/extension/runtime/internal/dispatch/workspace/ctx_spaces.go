package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxSpaces struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxSpaces) Get(
	ctx context.Context,
	id string,
) (
	result witabi.Result[wittypes.SpaceInfo, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Spaces.Get(ctx, id)
}

func (dispatch ctxSpaces) List(
	ctx context.Context,
) (
	result []wittypes.SpaceInfo,
	err error,
) {
	return dispatch.resolve(ctx).Spaces.List(ctx)
}
