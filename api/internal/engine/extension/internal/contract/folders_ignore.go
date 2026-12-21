package contract

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	ignoreFailure   = "contract: folders set-ignore-patterns %s: %w"
	ignoreTooMany   = "ignore list exceeds %d patterns"
	ignoreTooLong   = "ignore pattern exceeds %d bytes"
	ignoreTooLarge  = "ignore list exceeds %d bytes"
	ignoreNoFolder  = "folder %s"
	ignoreNoAccess  = "ignore patterns need a folder path the extension allocated or may reach"
	ignoreNoPathYet = "ignore patterns need a folder with a path"
)

func (f *Folders) SetIgnorePatterns(
	ctx context.Context,
	space string,
	key string,
	patterns []string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return folderResult(witabi.Unit{}, f.setIgnore(ctx, space, model.FolderKey(key), patterns)), nil
}

func (f *Folders) setIgnore(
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
	stored := findFolder(listed, key)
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

func (f *Folders) checkIgnoreAccess(
	ctx context.Context,
	space string,
	path string,
) error {
	if path == "" {
		return verdict.Denied{Denial: verdict.Refused{Reason: ignoreNoPathYet}}
	}
	resolved, err := resolveExisting(f.ports.Paths, filepath.Clean(path))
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
