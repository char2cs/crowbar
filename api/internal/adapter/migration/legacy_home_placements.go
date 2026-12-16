package migration

import "context"

type legacyHomePlacements struct {
	home LegacyHome
}

func NewLegacyHomePlacements(
	home LegacyHome,
) LegacyPlacements {
	return legacyHomePlacements{home: home}
}

func (p legacyHomePlacements) Chats(
	context.Context,
) (
	chats []LegacyChat,
	unread []string,
	err error,
) {
	return p.home.Chats, p.home.UnreadChats, nil
}

func (p legacyHomePlacements) Nodes(
	context.Context,
) (
	nodes []legacyNode,
	err error,
) {
	return p.home.Nodes, nil
}
