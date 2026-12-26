package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witinterop "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/interop"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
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
	result witabi.Result[string, wittypes.Error],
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
	result []witinterop.Entry,
	err error,
) {
	return dispatch.resolve(ctx).Interop.Catalogue(ctx)
}
