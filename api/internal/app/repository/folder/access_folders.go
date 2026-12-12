package folder

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type AccessFolders struct {
	repo   *Repository
	places placer
}

func NewAccessFolders(
	repo *Repository,
	roots SpaceRoots,
) *AccessFolders {
	return &AccessFolders{repo: repo, places: placer{repo: repo, roots: roots}}
}

func (a *AccessFolders) Place(
	ctx context.Context,
	threadID string,
) (
	place domainfolder.Place,
	err error,
) {
	found, err := a.places.of(ctx, domain.ThreadID(threadID))
	if err != nil {
		return domainfolder.Place{}, err
	}
	return domainfolder.Place{
		Root:      found.root,
		Space:     found.space,
		Owner:     found.owner,
		FolderKey: found.ownerKey,
	}, nil
}

func (a *AccessFolders) SpacePlace(
	ctx context.Context,
	space string,
) (
	place domainfolder.Place,
	err error,
) {
	root, err := a.places.spaceRoot(ctx, space)
	if err != nil {
		return domainfolder.Place{}, err
	}
	return domainfolder.Place{Root: root, Space: space}, nil
}

func (a *AccessFolders) IgnoreSources(
	ctx context.Context,
	space string,
) (
	sources []domainfolder.IgnoreSource,
	err error,
) {
	held, err := a.repo.rows.Get(ctx, space)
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
