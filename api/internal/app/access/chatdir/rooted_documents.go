package chatdir

import (
	"context"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type rootedDocuments struct {
	Documents
	chats Directory
}

func NewDocuments(
	placed Documents,
	chats Directory,
) Documents {
	return rootedDocuments{Documents: placed, chats: chats}
}

func (d rootedDocuments) Place(
	ctx context.Context,
	threadID string,
) (
	place domainplace.Document,
	err error,
) {
	place, err = d.Documents.Place(ctx, threadID)
	if err != nil {
		return place, err
	}
	place.Root, err = rooted(ctx, d.chats, threadID, place.Root)
	return place, err
}
