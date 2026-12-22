package handofffix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

type handoffPlacements struct {
	chats []tree.Chat
}

func (p handoffPlacements) Chats(
	context.Context,
) (
	[]tree.Chat,
	[]string,
	error,
) {
	return p.chats, nil, nil
}

func (p handoffPlacements) Nodes(
	context.Context,
) (
	[]tree.Node,
	error,
) {
	return nil, nil
}
