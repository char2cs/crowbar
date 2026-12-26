package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxDecorations struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxDecorations) Get(
	ctx context.Context,
	target wittypes.Target,
	surface string,
) (
	result []wittypes.Decoration,
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Get(ctx, target, surface)
}

func (dispatch ctxDecorations) Set(
	ctx context.Context,
	target wittypes.Target,
	surface string,
	items []wittypes.Decoration,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Set(ctx, target, surface, items)
}

func (dispatch ctxDecorations) Clear(
	ctx context.Context,
	target wittypes.Target,
	surface string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Clear(ctx, target, surface)
}
