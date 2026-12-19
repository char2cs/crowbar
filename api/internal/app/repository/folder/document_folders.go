package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	spot place.Document,
	err error,
) {
	found, err := d.places.of(ctx, thread.ID(threadID))
	if err != nil {
		return place.Document{}, err
	}
	return place.Document{Root: found.root, Owner: found.owner, FolderKey: found.ownerKey}, nil
}
