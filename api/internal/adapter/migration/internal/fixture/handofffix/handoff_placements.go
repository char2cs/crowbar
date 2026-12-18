package handofffix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
)

type handoffPlacements struct {
	chats []chat.Chat
}

func (p handoffPlacements) Chats(
	context.Context,
) (
	[]chat.Chat,
	[]string,
	error,
) {
	return p.chats, nil, nil
}

func (p handoffPlacements) Nodes(
	context.Context,
) (
	[]node.Node,
	error,
) {
	return nil, nil
}
