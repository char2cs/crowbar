package structure

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Creator struct {
	folders    CreateFolders
	extensions CreateExtensions
}

func NewCreator(
	folders CreateFolders,
	extensions CreateExtensions,
) *Creator {
	return &Creator{folders: folders, extensions: extensions}
}

func (c *Creator) Create(
	ctx context.Context,
	req CreateRequest,
) (
	layout tree.Tree,
	err error,
) {
	nearest, inOwned, err := c.folders.NearestOwned(ctx, req.Space, req.Parent)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: create folder %s: nearest owned: %w", req.ID, err)
	}
	if inOwned {
		if err = requireOwnerOn(c.extensions, nearest); err != nil {
			return tree.Tree{}, fmt.Errorf("structure: create folder %s: %w", req.ID, err)
		}
	}
	layout, err = c.folders.Create(ctx, req.Space, req.ID, req.Parent, req.Label, req.Index)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: create folder %s: %w", req.ID, err)
	}
	return layout, nil
}
