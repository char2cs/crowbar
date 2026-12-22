package handoffscan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type Snapshot struct {
	Home snapshot.Home
}

func (s Snapshot) Projects(
	context.Context,
) (
	projects []legacy.Project,
	err error,
) {
	return s.Home.Projects, nil
}

func (s Snapshot) Workspaces(
	context.Context,
) (
	workspaces []legacy.Workspace,
	err error,
) {
	return s.Home.Workspaces, nil
}

func (s Snapshot) Repos(
	context.Context,
) (
	repos []legacy.Repository,
	err error,
) {
	return s.Home.Repos, nil
}

func (s Snapshot) Chats(
	context.Context,
) (
	chats []tree.Chat,
	unread []string,
	err error,
) {
	return s.Home.Chats, s.Home.UnreadChats, nil
}

func (s Snapshot) Nodes(
	context.Context,
) (
	nodes []tree.Node,
	err error,
) {
	return s.Home.Nodes, nil
}
