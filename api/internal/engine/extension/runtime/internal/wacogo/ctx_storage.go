package wacogo

import "context"

type ctxStorage struct{ resolve func(context.Context) Imports }

func (dispatch ctxStorage) Get(
	ctx context.Context,
	key string,
) (
	result Result[*StorageEntry, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.Get(ctx, key)
}

func (dispatch ctxStorage) Set(
	ctx context.Context,
	key string,
	value []uint8,
	ifRevision *uint64,
) (
	result Result[uint64, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.Set(ctx, key, value, ifRevision)
}

func (dispatch ctxStorage) Delete(
	ctx context.Context,
	key string,
	ifRevision *uint64,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.Delete(ctx, key, ifRevision)
}

func (dispatch ctxStorage) Batch(
	ctx context.Context,
	ops []StorageOp,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.Batch(ctx, ops)
}

func (dispatch ctxStorage) List(
	ctx context.Context,
	prefix string,
) (
	result Result[[]string, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.List(ctx, prefix)
}

func (dispatch ctxStorage) BlobPut(
	ctx context.Context,
	key string,
	data []uint8,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobPut(ctx, key, data)
}

func (dispatch ctxStorage) BlobGet(
	ctx context.Context,
	key string,
) (
	result Result[*[]uint8, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobGet(ctx, key)
}

func (dispatch ctxStorage) BlobDelete(
	ctx context.Context,
	key string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobDelete(ctx, key)
}

func (dispatch ctxStorage) BlobList(
	ctx context.Context,
	prefix string,
) (
	result Result[[]string, Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobList(ctx, prefix)
}
