package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxInterop struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxInterop) Call(
	ctx context.Context,
	iface string,
	function string,
	args string,
) (
	result wit.Result[string, wit.Error],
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
	result []wit.InteropEntry,
	err error,
) {
	return dispatch.resolve(ctx).Interop.Catalogue(ctx)
}
