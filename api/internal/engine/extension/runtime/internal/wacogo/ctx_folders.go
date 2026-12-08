package wacogo

import "context"

type ctxFolders struct{ resolve func(context.Context) Imports }

func (dispatch ctxFolders) Upsert(
	ctx context.Context,
	spec FolderSpec,
	expectedRev *uint64,
) (
	result Result[Folder, Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.Upsert(ctx, spec, expectedRev)
}

func (dispatch ctxFolders) Remove(
	ctx context.Context,
	spaceId string,
	key string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.Remove(ctx, spaceId, key)
}

func (dispatch ctxFolders) List(
	ctx context.Context,
	spaceId string,
) (
	result Result[[]Folder, Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.List(ctx, spaceId)
}

func (dispatch ctxFolders) AllocatePath(
	ctx context.Context,
	spaceId string,
	hint string,
) (
	result Result[string, Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.AllocatePath(ctx, spaceId, hint)
}

func (dispatch ctxFolders) PutIcon(
	ctx context.Context,
	image []uint8,
) (
	result Result[string, Error],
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
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.SetIgnorePatterns(ctx, spaceId, key, patterns)
}
