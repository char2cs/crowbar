package migration

import (
	"context"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type cachedPlacements struct {
	home legacy.LegacyHome
}

func (c cachedPlacements) Chats(
	context.Context,
) (
	chats []legacy.LegacyChat,
	unread []string,
	err error,
) {
	return c.home.Chats, c.home.UnreadChats, nil
}

func (c cachedPlacements) Nodes(
	context.Context,
) (
	nodes []tree.Node,
	err error,
) {
	return c.home.Nodes, nil
}
