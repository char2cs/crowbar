package access

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Documents struct {
	places spot.Spot
}

func NewDocuments(
	repo *folder.Repository,
	roots spot.Roots,
) *Documents {
	return &Documents{places: spot.New(repo.Lookup(), roots)}
}

func (d *Documents) Place(
	ctx context.Context,
	threadID string,
) (
	place domainfolder.DocumentPlace,
	err error,
) {
	found, err := d.places.Of(ctx, domain.ThreadID(threadID))
	if err != nil {
		return domainfolder.DocumentPlace{}, err
	}
	return domainfolder.DocumentPlace{Root: found.Root, Owner: found.Owner, FolderKey: found.OwnerKey}, nil
}
