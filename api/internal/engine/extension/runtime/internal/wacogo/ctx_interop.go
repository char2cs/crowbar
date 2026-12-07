package wacogo

import "context"

type ctxInterop struct{ resolve func(context.Context) Imports }

func (dispatch ctxInterop) Call(
	ctx context.Context,
	iface string,
	function string,
	args string,
) (
	result Result[string, Error],
	err error,
) {
	return dispatch.resolve(ctx).Interop.Call(ctx, iface, function, args)
}

func (dispatch ctxInterop) Available(
	ctx context.Context,
	iface string,
) (
	result bool,
	err error,
) {
	return dispatch.resolve(ctx).Interop.Available(ctx, iface)
}

func (dispatch ctxInterop) Catalogue(
	ctx context.Context,
) (
	result []InteropEntry,
	err error,
) {
	return dispatch.resolve(ctx).Interop.Catalogue(ctx)
}
