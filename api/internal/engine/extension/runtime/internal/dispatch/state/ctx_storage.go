package state

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxStorage struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxStorage) Get(
	ctx context.Context,
	key string,
) (
	result witabi.Result[*witstorage.Entry, wittypes.Error],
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
	result witabi.Result[uint64, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.Set(ctx, key, value, ifRevision)
}

func (dispatch ctxStorage) Delete(
	ctx context.Context,
	key string,
	ifRevision *uint64,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.Delete(ctx, key, ifRevision)
}

func (dispatch ctxStorage) Batch(
	ctx context.Context,
	ops []witstorage.Op,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.Batch(ctx, ops)
}

func (dispatch ctxStorage) List(
	ctx context.Context,
	prefix string,
) (
	result witabi.Result[[]string, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.List(ctx, prefix)
}

func (dispatch ctxStorage) BlobPut(
	ctx context.Context,
	key string,
	data []uint8,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobPut(ctx, key, data)
}

func (dispatch ctxStorage) BlobGet(
	ctx context.Context,
	key string,
) (
	result witabi.Result[*[]uint8, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobGet(ctx, key)
}

func (dispatch ctxStorage) BlobDelete(
	ctx context.Context,
	key string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobDelete(ctx, key)
}

func (dispatch ctxStorage) BlobList(
	ctx context.Context,
	prefix string,
) (
	result witabi.Result[[]string, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Storage.BlobList(ctx, prefix)
}
