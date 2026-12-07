package wacogo

import "context"

type ctxFs struct{ resolve func(context.Context) Imports }

func (dispatch ctxFs) Read(
	ctx context.Context,
	path string,
	offset uint64,
	length uint32,
) (
	result Result[[]uint8, Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Read(ctx, path, offset, length)
}

func (dispatch ctxFs) Write(
	ctx context.Context,
	path string,
	data []uint8,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Write(ctx, path, data)
}

func (dispatch ctxFs) List(
	ctx context.Context,
	path string,
) (
	result Result[[]FsEntry, Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.List(ctx, path)
}

func (dispatch ctxFs) Stat(
	ctx context.Context,
	path string,
) (
	result Result[FsEntry, Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Stat(ctx, path)
}

func (dispatch ctxFs) Remove(
	ctx context.Context,
	path string,
	depth FsDepth,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Remove(ctx, path, depth)
}

func (dispatch ctxFs) Rename(
	ctx context.Context,
	from string,
	to string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Rename(ctx, from, to)
}

func (dispatch ctxFs) Mkdir(
	ctx context.Context,
	path string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Fs.Mkdir(ctx, path)
}
