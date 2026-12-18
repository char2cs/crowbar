package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type Home struct {
	Nodes       []node.Node
	Folders     []node.Folder
	Chats       []chat.Chat
	UnreadChats []string
	Workspaces  []workspace.Workspace
	Repos       []workspace.Repository
	Projects    []workspace.Project
}
