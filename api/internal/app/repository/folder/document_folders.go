package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type DocumentFolders struct {
	places placer
}

func NewDocumentFolders(
	repo *Repository,
	roots SpaceRoots,
) *DocumentFolders {
	return &DocumentFolders{places: placer{repo: repo, roots: roots}}
}

func (d *DocumentFolders) Place(
	ctx context.Context,
	threadID string,
) (
	place domainfolder.DocumentPlace,
	err error,
) {
	found, err := d.places.of(ctx, domain.ThreadID(threadID))
	if err != nil {
		return domainfolder.DocumentPlace{}, err
	}
	return domainfolder.DocumentPlace{Root: found.root, Owner: found.owner, FolderKey: found.ownerKey}, nil
}
