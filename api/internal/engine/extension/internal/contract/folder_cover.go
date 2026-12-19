package contract

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type FolderCover struct {
	lister port.FolderLister
}

func NewFolderCover(
	lister port.FolderLister,
) *FolderCover {
	return &FolderCover{lister: lister}
}

func (c *FolderCover) Covers(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	path string,
) (
	covered bool,
	err error,
) {
	owned, err := c.lister.List(ctx, owner, spaceID)
	if err != nil {
		return false, fmt.Errorf("contract: cover: list folders: %w", err)
	}
	return slices.ContainsFunc(owned, func(held folder.Folder) bool {
		return held.Path != "" && within(held.Path, path)
	}), nil
}
