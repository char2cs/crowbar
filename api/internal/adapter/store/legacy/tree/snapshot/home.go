package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

type Home struct {
	Nodes       []tree.Node
	Folders     []tree.Folder
	Chats       []tree.Chat
	UnreadChats []string
	Workspaces  []legacy.Workspace
	Repos       []legacy.Repository
	Projects    []legacy.Project
}
