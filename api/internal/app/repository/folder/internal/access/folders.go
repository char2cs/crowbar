package access

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainignore "github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Folders struct {
	look   store.Lookup
	places spot.Spot
}

func NewFolders(
	look store.Lookup,
	roots spot.Roots,
) *Folders {
	return &Folders{look: look, places: spot.New(look, roots)}
}

func (a *Folders) Place(
	ctx context.Context,
	threadID string,
) (
	place domainplace.Place,
	err error,
) {
	found, err := a.places.Of(ctx, thread.ID(threadID))
	if err != nil {
		return domainplace.Place{}, err
	}
	return domainplace.Place{
		Root:      found.Root,
		Space:     found.Space,
		Owner:     found.Owner,
		FolderKey: found.OwnerKey,
	}, nil
}

func (a *Folders) RowPlace(
	ctx context.Context,
	folderID string,
) (
	place domainplace.Place,
	err error,
) {
	found, err := presentRow(ctx, a.places, folderID)
	if err != nil {
		return domainplace.Place{}, err
	}
	return domainplace.Place{Root: found.Root, Space: found.Space, Owner: found.Owner, FolderKey: found.OwnerKey}, nil
}

func (a *Folders) SpacePlace(
	ctx context.Context,
	space string,
) (
	place domainplace.Place,
	err error,
) {
	root, err := a.places.SpaceRoot(ctx, space)
	if err != nil {
		return domainplace.Place{}, err
	}
	return domainplace.Place{Root: root, Space: space}, nil
}

func (a *Folders) IgnoreSources(
	ctx context.Context,
	space string,
) (
	sources []domainignore.Source,
	err error,
) {
	held, err := a.look.OfSpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder repository: ignore sources of space %s: %w", space, err)
	}
	for _, id := range slices.Sorted(maps.Keys(held.Ignore)) {
		stored, found := held.Tree.Folder(id)
		if found && stored.Path != "" {
			sources = append(sources, domainignore.Source{Base: stored.Path, Lines: held.Ignore[id]})
		}
	}
	return sources, nil
}
