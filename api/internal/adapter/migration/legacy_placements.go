package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type LegacyPlacements interface {
	Chats(ctx context.Context) (chats []LegacyChat, unread []string, err error)
	Nodes(ctx context.Context) ([]tree.Node, error)
}
