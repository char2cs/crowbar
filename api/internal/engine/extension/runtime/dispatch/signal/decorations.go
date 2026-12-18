package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxDecorations struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxDecorations) Get(
	ctx context.Context,
	target wit.Target,
	surface string,
) (
	result []wit.Decoration,
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Get(ctx, target, surface)
}

func (dispatch ctxDecorations) Set(
	ctx context.Context,
	target wit.Target,
	surface string,
	items []wit.Decoration,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Set(ctx, target, surface, items)
}

func (dispatch ctxDecorations) Clear(
	ctx context.Context,
	target wit.Target,
	surface string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Clear(ctx, target, surface)
}
