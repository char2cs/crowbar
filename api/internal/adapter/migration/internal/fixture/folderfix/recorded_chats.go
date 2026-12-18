package folderfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type RecordedChats struct {
	Records []chat.Record
	Err     error
}

func (c RecordedChats) Chats(
	context.Context,
	home.Home,
) (
	[]chat.Record,
	error,
) {
	return c.Records, c.Err
}
