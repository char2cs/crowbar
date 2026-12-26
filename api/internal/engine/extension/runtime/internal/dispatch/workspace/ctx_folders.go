package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxFolders struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxFolders) Upsert(
	ctx context.Context,
	spec wittypes.FolderSpec,
	expectedRev *uint64,
) (
	result witabi.Result[wittypes.Folder, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.Upsert(ctx, spec, expectedRev)
}

func (dispatch ctxFolders) Remove(
	ctx context.Context,
	spaceId string,
	key string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.Remove(ctx, spaceId, key)
}

func (dispatch ctxFolders) List(
	ctx context.Context,
	spaceId string,
) (
	result witabi.Result[[]wittypes.Folder, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.List(ctx, spaceId)
}

func (dispatch ctxFolders) AllocatePath(
	ctx context.Context,
	spaceId string,
	hint string,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.AllocatePath(ctx, spaceId, hint)
}

func (dispatch ctxFolders) PutIcon(
	ctx context.Context,
	image []uint8,
) (
	result witabi.Result[string, wittypes.Error],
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
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Folders.SetIgnorePatterns(ctx, spaceId, key, patterns)
}
