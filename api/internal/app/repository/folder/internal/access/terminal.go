package access

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Terminal struct {
	places spot.Spot
}

func NewTerminal(
	look store.Lookup,
	roots spot.Roots,
) *Terminal {
	return &Terminal{places: spot.New(look, roots)}
}

func (t *Terminal) ThreadPlace(
	ctx context.Context,
	threadID string,
) (
	place domainplace.Terminal,
	err error,
) {
	found, err := t.places.Of(ctx, thread.ID(threadID))
	if err != nil {
		return domainplace.Terminal{}, err
	}
	return domainplace.Terminal{SpaceID: found.Space, FolderID: found.FolderID, Cwd: found.Root}, nil
}

func (t *Terminal) SpaceRoot(
	ctx context.Context,
	spaceID string,
) (
	root string,
	err error,
) {
	return t.places.SpaceRoot(ctx, spaceID)
}
