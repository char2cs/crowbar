package system

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxFs struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxFs) Read(
	ctx context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	result witabi.Result[[]uint8, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Read(ctx, path, offset, length)
}

func (dispatch ctxFs) Write(
	ctx context.Context,
	path string,
	data []uint8,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Write(ctx, path, data)
}

func (dispatch ctxFs) List(
	ctx context.Context,
	path string,
) (
	result witabi.Result[[]witfs.Entry, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.List(ctx, path)
}

func (dispatch ctxFs) Stat(
	ctx context.Context,
	path string,
) (
	result witabi.Result[witfs.Entry, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Stat(ctx, path)
}

func (dispatch ctxFs) Remove(
	ctx context.Context,
	path string,
	depth witfs.Depth,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Remove(ctx, path, depth)
}

func (dispatch ctxFs) Rename(
	ctx context.Context,
	from string,
	to string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Rename(ctx, from, to)
}

func (dispatch ctxFs) Mkdir(
	ctx context.Context,
	path string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Mkdir(ctx, path)
}
