package creation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type folderCreator struct {
	folders    Folders
	extensions Extensions
}

func New(
	folders Folders,
	extensions Extensions,
) Creator {
	return &folderCreator{folders: folders, extensions: extensions}
}

func (c *folderCreator) Create(
	ctx context.Context,
	req request.Create,
) (
	layout tree.Tree,
	err error,
) {
	nearest, inOwned, err := c.folders.NearestOwned(ctx, req.Space, req.Parent)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: create folder %s: nearest owned: %w", req.ID, err)
	}
	if inOwned {
		if err = rule.RequireOwnerOn(c.extensions, nearest); err != nil {
			return tree.Tree{}, fmt.Errorf("structure: create folder %s: %w", req.ID, err)
		}
	}
	layout, err = c.folders.Create(ctx, req.Space, req.ID, req.Parent, req.Label, req.Index)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: create folder %s: %w", req.ID, err)
	}
	return layout, nil
}
