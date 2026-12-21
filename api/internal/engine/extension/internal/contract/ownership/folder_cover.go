package ownership

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type FolderCover struct {
	lister extensionfolder.Lister
}

func NewFolderCover(
	lister extensionfolder.Lister,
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
		return held.Path != "" && Within(held.Path, path)
	}), nil
}
