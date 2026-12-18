package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxFolders struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxFolders) Upsert(
	ctx context.Context,
	spec wit.FolderSpec,
	expectedRev *uint64,
) (
	result wit.Result[wit.Folder, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.Upsert(ctx, spec, expectedRev)
}

func (dispatch ctxFolders) Remove(
	ctx context.Context,
	spaceId string,
	key string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.Remove(ctx, spaceId, key)
}

func (dispatch ctxFolders) List(
	ctx context.Context,
	spaceId string,
) (
	result wit.Result[[]wit.Folder, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.List(ctx, spaceId)
}

func (dispatch ctxFolders) AllocatePath(
	ctx context.Context,
	spaceId string,
	hint string,
) (
	result wit.Result[string, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.AllocatePath(ctx, spaceId, hint)
}

func (dispatch ctxFolders) PutIcon(
	ctx context.Context,
	image []uint8,
) (
	result wit.Result[string, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.PutIcon(ctx, image)
}

func (dispatch ctxFolders) SetIgnorePatterns(
	ctx context.Context,
	spaceId string,
	key string,
	patterns []string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.SetIgnorePatterns(ctx, spaceId, key, patterns)
}
