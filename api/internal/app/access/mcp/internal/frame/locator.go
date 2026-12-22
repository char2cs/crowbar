package frame

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/port"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Locator interface {
	Locate(
		ctx context.Context,
		verified caller.Verified,
	) (
		found Location,
		err error,
	)
}

type locator struct {
	folders caller.Folders
	spaces  port.Spaces
}

func NewLocator(
	folders caller.Folders,
	spaces port.Spaces,
) Locator {
	return &locator{folders: folders, spaces: spaces}
}

func (l *locator) Locate(
	ctx context.Context,
	verified caller.Verified,
) (
	found Location,
	err error,
) {
	snapshot, err := l.folders.Tree(ctx, verified.SpaceID)
	if err != nil {
		return found, fmt.Errorf("mcp: folders of space %s: %w", verified.SpaceID, err)
	}
	placement, placed := snapshot.Tree.Placement(thread.ID(verified.ThreadID))
	if !placed {
		return found, fmt.Errorf("mcp: thread %s: %w", verified.ThreadID, problem.ErrNotFound)
	}
	held, exists := snapshot.Tree.Folder(placement.Folder)
	if !exists && placement.Folder != "" {
		return found, fmt.Errorf("mcp: folder %s: %w", placement.Folder, problem.ErrNotFound)
	}
	root, err := l.spaces.Get(ctx, verified.SpaceID)
	if err != nil {
		return found, fmt.Errorf("mcp: space %s: %w", verified.SpaceID, err)
	}
	return Location{
		Caller: caller.Caller{
			ThreadID:   verified.ThreadID,
			SpaceID:    verified.SpaceID,
			ProviderID: verified.ProviderID,
			Folder:     held,
		},
		Tree:      snapshot.Tree,
		SpaceRoot: root.Root,
	}, nil
}
