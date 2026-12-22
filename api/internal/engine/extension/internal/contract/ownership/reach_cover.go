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
	allocated, err := c.allocated(ctx, owner, spaceID, filepath.Clean(path), resolved)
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

func (c *reachCover) allocated(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	named string,
	resolved string,
) (
	allocated bool,
	err error,
) {
	allocated, err = Allocated(ctx, c.ports.Allocations, owner, spaceID, resolved)
	if err != nil || allocated {
		return allocated, err
	}
	for dir := named; ; dir = filepath.Dir(dir) {
		allocated, err = c.holds(ctx, owner, spaceID, dir, resolved)
		if err != nil || allocated {
			return allocated, err
		}
		if filepath.Dir(dir) == dir {
			return false, nil
		}
	}
}

func (c *reachCover) holds(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	dir string,
	resolved string,
) (
	holding bool,
	err error,
) {
	allocated, err := c.ports.Allocations.Allocated(ctx, owner, spaceID, dir)
	if err != nil || !allocated {
		return false, err
	}
	base, err := c.resolve(dir)
	if err != nil {
		return false, err
	}
	return Within(base, resolved), nil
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
	allocations folderport.FoldersAllocations,
	owner extension.ID,
	spaceID string,
	resolved string,
) (
	allocated bool,
	err error,
) {
	for dir := resolved; ; dir = filepath.Dir(dir) {
		allocated, err = allocations.Allocated(ctx, owner, spaceID, dir)
		if err != nil || allocated {
			return allocated, err
		}
		if filepath.Dir(dir) == dir {
			return false, nil
		}
	}
}
