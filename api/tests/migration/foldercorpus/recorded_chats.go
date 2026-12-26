package foldercorpus

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type RecordedChats struct {
	Records []legacy.ChatRecord
	Err     error
}

func (c RecordedChats) Chats(
	context.Context,
	home.Home,
) (
	[]legacy.ChatRecord,
	error,
) {
	return c.Records, c.Err
}
