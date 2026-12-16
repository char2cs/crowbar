package migration

import (
	"context"
)

type LegacyPlacements interface {
	Chats(ctx context.Context) (chats []LegacyChat, unread []string, err error)
	Nodes(ctx context.Context) ([]legacyNode, error)
}
