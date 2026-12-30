package access

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Documents struct {
	places spot.Spot
}

func NewDocuments(
	look store.Lookup,
	roots spot.Roots,
) *Documents {
	return &Documents{places: spot.New(look, roots)}
}

func (d *Documents) Place(
	ctx context.Context,
	threadID string,
) (
	place domainplace.Document,
	err error,
) {
	found, err := d.places.Of(ctx, thread.ID(threadID))
	if err != nil {
		return domainplace.Document{}, err
	}
	return domainplace.Document{Root: found.Root, Owner: found.Owner, FolderKey: found.OwnerKey}, nil
}

func (d *Documents) RowPlace(
	ctx context.Context,
	folderID string,
) (
	place domainplace.Document,
	err error,
) {
	found, err := presentRow(ctx, d.places, folderID)
	if err != nil {
		return domainplace.Document{}, err
	}
	return domainplace.Document{Root: found.Root, Owner: found.Owner, FolderKey: found.OwnerKey}, nil
}
