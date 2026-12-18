package ownership

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Folder struct {
	lister port.FolderLister
}

func NewFolder(
	lister port.FolderLister,
) *Folder {
	return &Folder{lister: lister}
}

func (c *Folder) Covers(
	ctx context.Context,
	owner domain.ExtensionID,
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
