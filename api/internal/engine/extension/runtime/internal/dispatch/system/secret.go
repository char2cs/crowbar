package system

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxSecret struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxSecret) Get(
	ctx context.Context,
	name string,
) (
	result witabi.Result[*string, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Get(ctx, name)
}

func (dispatch ctxSecret) Set(
	ctx context.Context,
	name string,
	value string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Set(ctx, name, value)
}

func (dispatch ctxSecret) Delete(
	ctx context.Context,
	name string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Secret.Delete(ctx, name)
}
