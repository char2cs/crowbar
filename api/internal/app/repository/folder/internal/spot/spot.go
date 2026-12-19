package spot

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/lookup"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Spot struct {
	lookup lookup.Lookup
	roots  Roots
}

func New(
	lookup lookup.Lookup,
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
	root, err := p.rootOf(ctx, held.Tree.Space(), held.Tree.PathOf(at.Folder))
	if err != nil {
		return Placed{}, err
	}
	found = Placed{Space: held.Tree.Space(), FolderID: at.Folder, Root: root}
	if nearest, owned := place.NearestOwnedFolder(held.Tree, at.Folder); owned {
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
