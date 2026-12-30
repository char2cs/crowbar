package chatdir

import (
	"context"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type rootedTerminal struct {
	Terminal
	chats Directory
}

func NewTerminal(
	placed Terminal,
	chats Directory,
) Terminal {
	return rootedTerminal{Terminal: placed, chats: chats}
}

func (t rootedTerminal) ThreadPlace(
	ctx context.Context,
	threadID string,
) (
	place domainplace.Terminal,
	err error,
) {
	place, err = t.Terminal.ThreadPlace(ctx, threadID)
	if err != nil {
		return place, err
	}
	place.Cwd, err = rooted(ctx, t.chats, threadID, place.Cwd)
	return place, err
}
