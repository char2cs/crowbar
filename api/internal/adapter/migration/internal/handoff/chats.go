package handoff

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

type Chats interface {
	Chats(ctx context.Context) (chats []tree.Chat, unread []string, err error)
}
