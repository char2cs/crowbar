package wacogo

import "context"

type ctxDecorations struct{ resolve func(context.Context) Imports }

func (dispatch ctxDecorations) Get(
	ctx context.Context,
	target Target,
	surface string,
) (
	result []Decoration,
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Get(ctx, target, surface)
}

func (dispatch ctxDecorations) Set(
	ctx context.Context,
	target Target,
	surface string,
	items []Decoration,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Set(ctx, target, surface, items)
}

func (dispatch ctxDecorations) Clear(
	ctx context.Context,
	target Target,
	surface string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Decorations.Clear(ctx, target, surface)
}
