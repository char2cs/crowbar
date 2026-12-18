package placements

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
)

type Placements interface {
	Chats(ctx context.Context) (chats []chat.Chat, unread []string, err error)
	Nodes(ctx context.Context) ([]node.Node, error)
}
