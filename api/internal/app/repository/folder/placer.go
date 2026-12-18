package folder

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type placer struct {
	repo  *Repository
	roots SpaceRoots
}

func (p placer) of(
	ctx context.Context,
	thread domain.ThreadID,
) (
	found placed,
	err error,
) {
	held, err := p.repo.lookup().ofThread(ctx, thread)
	if err != nil {
		return placed{}, fmt.Errorf("folder repository: place of %s: %w", thread, err)
	}
	at, _ := held.Tree.Placement(thread)
	root, err := p.rootOf(ctx, held.Tree.Space(), held.Tree.PathOf(at.Folder))
	if err != nil {
		return placed{}, err
	}
	found = placed{space: held.Tree.Space(), folderID: at.Folder, root: root}
	if nearest, owned := place.NearestOwnedFolder(held.Tree, at.Folder); owned {
		found.owner = nearest.Owner().String()
		found.ownerKey = nearest.OwnerKey
	}
	return found, nil
}

func (p placer) rootOf(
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
	return p.spaceRoot(ctx, space)
}

func (p placer) spaceRoot(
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
