package access

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Folders struct {
	repo   *folder.Repository
	places spot.Spot
}

func NewFolders(
	repo *folder.Repository,
	roots spot.Roots,
) *Folders {
	return &Folders{repo: repo, places: spot.New(repo.Lookup(), roots)}
}

func (a *Folders) Place(
	ctx context.Context,
	threadID string,
) (
	place domainfolder.Place,
	err error,
) {
	found, err := a.places.Of(ctx, domain.ThreadID(threadID))
	if err != nil {
		return domainfolder.Place{}, err
	}
	return domainfolder.Place{
		Root:      found.Root,
		Space:     found.Space,
		Owner:     found.Owner,
		FolderKey: found.OwnerKey,
	}, nil
}

func (a *Folders) SpacePlace(
	ctx context.Context,
	space string,
) (
	place domainfolder.Place,
	err error,
) {
	root, err := a.places.SpaceRoot(ctx, space)
	if err != nil {
		return domainfolder.Place{}, err
	}
	return domainfolder.Place{Root: root, Space: space}, nil
}

func (a *Folders) IgnoreSources(
	ctx context.Context,
	space string,
) (
	sources []domainfolder.IgnoreSource,
	err error,
) {
	held, err := a.repo.Lookup().OfSpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder repository: ignore sources of space %s: %w", space, err)
	}
	for _, id := range slices.Sorted(maps.Keys(held.Ignore)) {
		stored, found := held.Tree.Folder(id)
		if found && stored.Path != "" {
			sources = append(sources, domainfolder.IgnoreSource{Base: stored.Path, Lines: held.Ignore[id]})
		}
	}
	return sources, nil
}
