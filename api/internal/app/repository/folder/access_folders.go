package folder

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	spot place.Place,
	err error,
) {
	found, err := a.places.of(ctx, thread.ID(threadID))
	if err != nil {
		return place.Place{}, err
	}
	return place.Place{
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
	spot place.Place,
	err error,
) {
	root, err := a.places.spaceRoot(ctx, space)
	if err != nil {
		return place.Place{}, err
	}
	return place.Place{Root: root, Space: space}, nil
}

func (a *AccessFolders) IgnoreSources(
	ctx context.Context,
	space string,
) (
	sources []ignore.Source,
	err error,
) {
	held, err := a.repo.rows.Get(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder repository: ignore sources of space %s: %w", space, err)
	}
	for _, id := range slices.Sorted(maps.Keys(held.Ignore)) {
		stored, found := held.Tree.Folder(id)
		if found && stored.Path != "" {
			sources = append(sources, ignore.Source{Base: stored.Path, Lines: held.Ignore[id]})
		}
	}
	return sources, nil
}
