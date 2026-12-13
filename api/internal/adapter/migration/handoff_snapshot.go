package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type handoffSnapshot struct {
	home LegacyHome
}

func (s handoffSnapshot) Projects(
	context.Context,
) (
	projects []domain.Project,
	err error,
) {
	return s.home.Projects, nil
}

func (s handoffSnapshot) Workspaces(
	context.Context,
) (
	workspaces []domain.Workspace,
	err error,
) {
	return s.home.Workspaces, nil
}

func (s handoffSnapshot) Repos(
	context.Context,
) (
	repos []domain.Repository,
	err error,
) {
	return s.home.Repos, nil
}

func (s handoffSnapshot) Chats(
	context.Context,
) (
	chats []LegacyChat,
	unread []string,
	err error,
) {
	return s.home.Chats, s.home.UnreadChats, nil
}

func (s handoffSnapshot) Nodes(
	context.Context,
) (
	nodes []tree.Node,
	err error,
) {
	return s.home.Nodes, nil
}
