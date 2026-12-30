package chatdir

import (
	"context"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type rootedFolders struct {
	Folders
	chats Directory
}

func NewFolders(
	placed Folders,
	chats Directory,
) Folders {
	return rootedFolders{Folders: placed, chats: chats}
}

func (f rootedFolders) Place(
	ctx context.Context,
	threadID string,
) (
	place domainplace.Place,
	err error,
) {
	place, err = f.Folders.Place(ctx, threadID)
	if err != nil {
		return place, err
	}
	place.Root, err = rooted(ctx, f.chats, threadID, place.Root)
	return place, err
}
