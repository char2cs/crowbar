package folderhost

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	removeFailure = "contract: folders remove %s: %w"
	removeLeased  = "folder is under another call's lease"
	removeGuarded = "only the user or the prepare action that made this folder removes it now"
	removeHolds   = "folder still holds threads: delete them first"
)

func (f *folders) Remove(
	ctx context.Context,
	space string,
	key string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.FolderResult(runtime.Unit{}, f.remove(ctx, space, model.FolderKey(key))), nil
}

func (f *folders) remove(
	ctx context.Context,
	space string,
	key model.FolderKey,
) error {
	call, err := bound.Required(ctx)
	if err != nil {
		return err
	}
	listed, err := f.ports.Lister.List(ctx, f.owner, space)
	if err != nil {
		return fmt.Errorf(removeFailure, key, err)
	}
	if stored := wire.FindFolder(listed, key); stored != nil {
		if err = f.permitRemoval(ctx, call, space, *stored); err != nil {
			return err
		}
	}
	if err = f.ports.Writer.Remove(ctx, f.owner, space, key); err != nil {
		return fmt.Errorf(removeFailure, key, err)
	}
	return nil
}

func (f *folders) permitRemoval(
	ctx context.Context,
	call model.Context,
	space string,
	stored folder.Folder,
) error {
	key := model.FolderKey(stored.OwnerKey)
	if f.leasedByOther(ctx, stored) {
		return verdict.Denied{Denial: verdict.Refused{Reason: removeLeased}}
	}
	pathExists := stored.Path != "" && f.ports.Paths.Exists(stored.Path)
	guarded := pathExists || stored.State.Kind != folder.StateReady
	if guarded && !f.mayRemove(ctx, call, key) {
		return verdict.Denied{Denial: verdict.Refused{Reason: removeGuarded}}
	}
	if !pathExists {
		return nil
	}
	return f.refuseHeldThreads(ctx, space, key)
}

func (f *folders) mayRemove(
	ctx context.Context,
	call model.Context,
	key model.FolderKey,
) bool {
	byUser := call.Origin.IsUser()
	byPrepare := f.ports.Creations.CreatedFolder(ctx, key) && f.ports.Call.InPrepare(ctx)
	return byUser || byPrepare
}

func (f *folders) leasedByOther(
	ctx context.Context,
	stored folder.Folder,
) bool {
	if stored.State.Kind != folder.StateBusy {
		return false
	}
	return f.ports.Call.OpenOperation(ctx) != stored.State.Operation
}

func (f *folders) refuseHeldThreads(
	ctx context.Context,
	space string,
	key model.FolderKey,
) error {
	held, err := f.ports.Threads.List(ctx, f.owner, space, key)
	if err != nil {
		return fmt.Errorf(removeFailure, key, err)
	}
	if len(held) > 0 {
		return fault.Invalid{Reason: removeHolds}
	}
	return nil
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
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.FolderResult(runtime.Unit{}, f.setIgnore(ctx, space, model.FolderKey(key), patterns)), nil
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
	stored := wire.FindFolder(listed, key)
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
		return verdict.Denied{Denial: verdict.Refused{Reason: ignoreNoPathYet}}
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
		return verdict.Denied{Denial: verdict.Refused{Reason: ignoreNoAccess}}
	}
	return nil
}

func checkIgnoreLimits(
	patterns []string,
) error {
	if len(patterns) > ceiling.MaxIgnorePatternsPerFolder {
		return fault.Invalid{Reason: fmt.Sprintf(ignoreTooMany, ceiling.MaxIgnorePatternsPerFolder)}
	}
	total := 0
	for _, pattern := range patterns {
		if len(pattern) > ceiling.MaxIgnorePatternBytes {
			return fault.Invalid{Reason: fmt.Sprintf(ignoreTooLong, ceiling.MaxIgnorePatternBytes)}
		}
		total += len(pattern)
	}
	if total > ceiling.MaxIgnorePatternsBytes {
		return fault.Invalid{Reason: fmt.Sprintf(ignoreTooLarge, ceiling.MaxIgnorePatternsBytes)}
	}
	return nil
}
