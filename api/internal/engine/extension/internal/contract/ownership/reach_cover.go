package ownership

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const coverFailure = "contract: cover: %s: %w"

type reachCover struct {
	ports CoverPorts
}

func NewCover(
	ports CoverPorts,
) constraintport.ConstraintsCover {
	return &reachCover{ports: ports}
}

func (c *reachCover) Covers(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	path string,
) (
	covered bool,
	err error,
) {
	resolved, err := c.resolve(path)
	if err != nil {
		return false, err
	}
	allocated, err := Allocated(ctx, c.ports.Paths, c.ports.Allocations, c.ports.CrowbarHome, owner, spaceID, resolved)
	if err != nil {
		return false, fmt.Errorf(coverFailure, "allocations", err)
	}
	if allocated {
		return true, nil
	}
	granted, err := c.granted(ctx, owner)
	if err != nil || !granted {
		return false, err
	}
	return c.insideSpace(ctx, spaceID, resolved)
}

func (c *reachCover) resolve(
	path string,
) (
	resolved string,
	err error,
) {
	resolved, err = ResolveExisting(c.ports.Paths, filepath.Clean(path))
	if err != nil {
		return "", fault.Failed{Reason: err.Error()}
	}
	return resolved, nil
}

func (c *reachCover) granted(
	ctx context.Context,
	owner extension.ID,
) (
	granted bool,
	err error,
) {
	for _, capability := range []registry.Capability{registry.FSReadCapability, registry.FSReadWriteCapability} {
		err = c.ports.Grants.Check(ctx, owner, capability)
		var denied verdict.Denied
		if errors.As(err, &denied) {
			continue
		}
		if err != nil {
			return false, fmt.Errorf(coverFailure, "grant", err)
		}
		return true, nil
	}
	return false, nil
}

func (c *reachCover) insideSpace(
	ctx context.Context,
	spaceID string,
	resolved string,
) (
	inside bool,
	err error,
) {
	stored, err := c.ports.Spaces.Get(ctx, spaceID)
	if err != nil {
		return false, fmt.Errorf(coverFailure, "space", err)
	}
	if stored.Root == "" {
		return false, nil
	}
	root, err := c.resolve(stored.Root)
	if err != nil {
		return false, err
	}
	home, err := c.resolve(c.ports.Home)
	if err != nil {
		return false, err
	}
	return !Within(root, home) && Within(root, resolved), nil
}

func Allocated(
	ctx context.Context,
	paths folderport.FoldersPaths,
	allocations folderport.FoldersAllocations,
	crowbarHome string,
	owner extension.ID,
	spaceID string,
	resolved string,
) (
	allocated bool,
	err error,
) {
	written, err := underHome(paths, crowbarHome, resolved)
	if err != nil {
		return false, err
	}
	for dir := written; ; dir = filepath.Dir(dir) {
		allocated, err = allocations.Allocated(ctx, owner, spaceID, dir)
		if err != nil || allocated {
			return allocated, err
		}
		if filepath.Dir(dir) == dir {
			return false, nil
		}
	}
}

func underHome(
	paths folderport.FoldersPaths,
	home string,
	resolved string,
) (
	written string,
	err error,
) {
	real, err := ResolveExisting(paths, filepath.Clean(home))
	if err != nil {
		return "", fault.Failed{Reason: err.Error()}
	}
	if !Within(real, resolved) {
		return resolved, nil
	}
	below, err := filepath.Rel(real, resolved)
	if err != nil {
		return "", fault.Failed{Reason: err.Error()}
	}
	return filepath.Join(home, below), nil
}
