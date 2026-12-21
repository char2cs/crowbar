package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const upsertFailure = "contract: folders upsert %s: %w"

func (f *Folders) Upsert(
	ctx context.Context,
	wired wittypes.FolderSpec,
	expectedRev *uint64,
) (
	result witabi.Result[wittypes.Folder, wittypes.Error],
	err error,
) {
	return folderResult(f.upsert(ctx, wired, expectedRev)), nil
}

func (f *Folders) upsert(
	ctx context.Context,
	wired wittypes.FolderSpec,
	expectedRev *uint64,
) (
	written wittypes.Folder,
	err error,
) {
	call, err := f.call(ctx)
	if err != nil {
		return wittypes.Folder{}, err
	}
	listed, err := f.ports.Lister.List(ctx, f.owner, wired.SpaceId)
	if err != nil {
		return wittypes.Folder{}, fmt.Errorf(upsertFailure, wired.Key, err)
	}
	spec, err := modelSpec(wired, f.ports.Call.OpenOperation(ctx))
	if err != nil {
		return wittypes.Folder{}, err
	}
	current := findFolder(listed, spec.Key)
	revision, err := f.admit(ctx, call, spec, listed, expectedRev)
	if err != nil {
		return wittypes.Folder{}, err
	}
	stored, err := f.ports.Writer.Upsert(ctx, f.owner, spec, revision)
	if err != nil {
		return wittypes.Folder{}, fmt.Errorf(upsertFailure, spec.Key, err)
	}
	f.ports.Creations.RecordFolder(ctx, spec.Key)
	if err = f.placeThreads(ctx, call, spec, current); err != nil {
		return wittypes.Folder{}, err
	}
	return wireFolder(stored, folderKeys(listed)), nil
}

func (f *Folders) admit(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	listed []folder.Folder,
	expectedRev *uint64,
) (
	revision uint64,
	err error,
) {
	current := findFolder(listed, spec.Key)
	if current == nil && len(listed) >= quota.MaxOwnedFolders {
		return 0, ceiling.ErrFull
	}
	revision, err = checkRevision(expectedRev, current)
	if err != nil {
		return 0, err
	}
	if err = f.checkChangedPath(ctx, spec, current); err != nil {
		return 0, err
	}
	return revision, f.checkForThread(ctx, call, spec, current)
}

func (f *Folders) checkChangedPath(
	ctx context.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	unchanged := spec.Path == "" || spec.Path == heldPath(current)
	if unchanged {
		return nil
	}
	return f.checkPath(ctx, spec.SpaceID, spec.Path)
}

func checkRevision(
	expectedRev *uint64,
	current *folder.Folder,
) (
	revision uint64,
	err error,
) {
	if expectedRev == nil {
		return 0, nil
	}
	if current == nil {
		return 0, storageop.Conflict{}
	}
	if *expectedRev != current.Rev {
		return 0, storageop.Conflict{Revision: current.Rev}
	}
	return *expectedRev, nil
}
