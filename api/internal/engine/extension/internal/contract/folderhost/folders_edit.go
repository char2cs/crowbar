package folderhost

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderwire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const upsertFailure = "contract: folders upsert %s: %w"

func (f *folders) Upsert(
	ctx context.Context,
	wired wittypes.FolderSpec,
	expectedRev *uint64,
) (
	result witabi.Result[wittypes.Folder, wittypes.Error],
	err error,
) {
	return witresult.FolderResult(f.upsert(ctx, wired, expectedRev)), nil
}

func (f *folders) upsert(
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
	spec, err := folderwire.ModelSpec(wired, f.ports.Call.OpenOperation(ctx))
	if err != nil {
		return wittypes.Folder{}, err
	}
	current := ownership.FindFolder(listed, spec.Key)
	revision, err := f.Admit(ctx, call, spec, listed, expectedRev)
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
	return folderwire.Folder(stored, ownership.FolderKeys(listed)), nil
}

func (f *folders) Admit(
	ctx context.Context,
	call model.Context,
	spec model.FolderSpec,
	listed []folder.Folder,
	expectedRev *uint64,
) (
	revision uint64,
	err error,
) {
	current := ownership.FindFolder(listed, spec.Key)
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

func (f *folders) checkChangedPath(
	ctx context.Context,
	spec model.FolderSpec,
	current *folder.Folder,
) error {
	unchanged := spec.Path == "" || spec.Path == ownership.HeldPath(current)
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

const (
	iconTooLarge = "icon exceeds %d bytes"
	iconNotImage = "icon must be an image file"
	iconFailure  = "contract: folders put-icon: %w"
	imageType    = "image/"
)

func (f *folders) PutIcon(
	ctx context.Context,
	image []uint8,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	return witresult.FolderResult(f.putIcon(ctx, image)), nil
}

func (f *folders) putIcon(
	ctx context.Context,
	image []byte,
) (
	reference string,
	err error,
) {
	if len(image) > quota.MaxFolderIcon {
		return "", fault.Invalid{Reason: fmt.Sprintf(iconTooLarge, quota.MaxFolderIcon)}
	}
	if !strings.HasPrefix(http.DetectContentType(image), imageType) {
		return "", fault.Invalid{Reason: iconNotImage}
	}
	reference, err = f.ports.Icons.PutIcon(ctx, image)
	if err != nil {
		return "", fmt.Errorf(iconFailure, err)
	}
	return reference, nil
}

const (
	ignoreFailure   = "contract: folders set-ignore-patterns %s: %w"
	ignoreTooMany   = "ignore list exceeds %d patterns"
	ignoreTooLong   = "ignore pattern exceeds %d bytes"
	ignoreTooLarge  = "ignore list exceeds %d bytes"
	ignoreNoFolder  = "folder %s"
	ignoreNoAccess  = "ignore patterns need a folder path the extension allocated or may reach"
	ignoreNoPathYet = "ignore patterns need a folder with a path"
)

func (f *folders) SetIgnorePatterns(
	ctx context.Context,
	space string,
	key string,
	patterns []string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.FolderResult(witabi.Unit{}, f.setIgnore(ctx, space, model.FolderKey(key), patterns)), nil
}

func (f *folders) setIgnore(
	ctx context.Context,
	space string,
	key model.FolderKey,
	patterns []string,
) error {
	if err := checkIgnoreLimits(patterns); err != nil {
		return err
	}
	listed, err := f.ports.Lister.List(ctx, f.owner, space)
	if err != nil {
		return fmt.Errorf(ignoreFailure, key, err)
	}
	stored := ownership.FindFolder(listed, key)
	if stored == nil {
		return fault.NotFound{What: fmt.Sprintf(ignoreNoFolder, key)}
	}
	if err = f.checkIgnoreAccess(ctx, space, stored.Path); err != nil {
		return err
	}
	if err = f.ports.Ignore.SetIgnorePatterns(ctx, f.owner, space, key, patterns); err != nil {
		return fmt.Errorf(ignoreFailure, key, err)
	}
	return nil
}

func (f *folders) checkIgnoreAccess(
	ctx context.Context,
	space string,
	path string,
) error {
	if path == "" {
		return verdict.Denied{Denial: verdict.Refuse(ignoreNoPathYet)}
	}
	resolved, err := ownership.ResolveExisting(f.ports.Paths, filepath.Clean(path))
	if err != nil {
		return fault.Failed{Reason: err.Error()}
	}
	allocated, err := f.insideAllocation(ctx, space, resolved)
	if err != nil {
		return err
	}
	if !allocated && !f.ports.Grants.CoversPath(ctx, f.owner, resolved) {
		return verdict.Denied{Denial: verdict.Refuse(ignoreNoAccess)}
	}
	return nil
}

func checkIgnoreLimits(
	patterns []string,
) error {
	if len(patterns) > quota.MaxIgnorePatternsPerFolder {
		return fault.Invalid{Reason: fmt.Sprintf(ignoreTooMany, quota.MaxIgnorePatternsPerFolder)}
	}
	total := 0
	for _, pattern := range patterns {
		if len(pattern) > quota.MaxIgnorePatternBytes {
			return fault.Invalid{Reason: fmt.Sprintf(ignoreTooLong, quota.MaxIgnorePatternBytes)}
		}
		total += len(pattern)
	}
	if total > quota.MaxIgnorePatternsBytes {
		return fault.Invalid{Reason: fmt.Sprintf(ignoreTooLarge, quota.MaxIgnorePatternsBytes)}
	}
	return nil
}
