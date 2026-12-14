package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type LegacyHome struct {
	Nodes       []tree.Node
	Folders     []tree.Folder
	Chats       []LegacyChat
	UnreadChats []string
	Workspaces  []legacyWorkspace
	Repos       []legacyRepository
	Projects    []legacyProject
}
