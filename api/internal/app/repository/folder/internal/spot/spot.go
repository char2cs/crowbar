package spot

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Spot struct {
	lookup store.Lookup
	roots  Roots
}

func New(
	lookup store.Lookup,
	roots Roots,
) Spot {
	return Spot{lookup: lookup, roots: roots}
}

func (p Spot) Of(
	ctx context.Context,
	thread domainthread.ID,
) (
	found Placed,
	err error,
) {
	held, err := p.lookup.OfThread(ctx, thread)
	if err != nil {
		return Placed{}, fmt.Errorf("folder repository: place of %s: %w", thread, err)
	}
	at, _ := held.Tree.Placement(thread)
	return p.placed(ctx, held.Tree, at.Folder)
}

func (p Spot) Row(
	ctx context.Context,
	folderID string,
) (
	found Placed,
	err error,
) {
	held, err := p.lookup.OfFolder(ctx, folderID)
	if err != nil {
		return Placed{}, fmt.Errorf("folder repository: place of row %s: %w", folderID, err)
	}
	return p.placed(ctx, held.Tree, folderID)
}

func (p Spot) placed(
	ctx context.Context,
	layout tree.Tree,
	folderID string,
) (
	found Placed,
	err error,
) {
	root, err := p.rootOf(ctx, layout.Space(), layout.PathOf(folderID))
	if err != nil {
		return Placed{}, err
	}
	found = Placed{Space: layout.Space(), FolderID: folderID, Root: root}
	if nearest, owned := place.NearestOwnedFolder(layout, folderID); owned {
		found.Owner = nearest.Owner().String()
		found.OwnerKey = nearest.OwnerKey
	}
	return found, nil
}

func (p Spot) rootOf(
	ctx context.Context,
	space string,
	path string,
) (
	string,
	error,
) {
	if path != "" {
		return path, nil
	}
	return p.SpaceRoot(ctx, space)
}

func (p Spot) SpaceRoot(
	ctx context.Context,
	space string,
) (
	root string,
	err error,
) {
	held, err := p.roots.Get(ctx, space)
	if err != nil {
		return "", fmt.Errorf("folder repository: root of space %s: %w", space, err)
	}
	return held.Root, nil
}
