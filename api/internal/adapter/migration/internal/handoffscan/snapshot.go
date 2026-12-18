package handoffscan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type Snapshot struct {
	Home snapshot.Home
}

func (s Snapshot) Projects(
	context.Context,
) (
	projects []workspace.Project,
	err error,
) {
	return s.Home.Projects, nil
}

func (s Snapshot) Workspaces(
	context.Context,
) (
	workspaces []workspace.Workspace,
	err error,
) {
	return s.Home.Workspaces, nil
}

func (s Snapshot) Repos(
	context.Context,
) (
	repos []workspace.Repository,
	err error,
) {
	return s.Home.Repos, nil
}

func (s Snapshot) Chats(
	context.Context,
) (
	chats []chat.Chat,
	unread []string,
	err error,
) {
	return s.Home.Chats, s.Home.UnreadChats, nil
}

func (s Snapshot) Nodes(
	context.Context,
) (
	nodes []node.Node,
	err error,
) {
	return s.Home.Nodes, nil
}
