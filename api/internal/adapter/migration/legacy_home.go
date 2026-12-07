package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type LegacyHome struct {
	Nodes       []tree.Node
	Folders     []tree.Folder
	Chats       []LegacyChat
	UnreadChats []string
	Workspaces  []domain.Workspace
	Repos       []domain.Repository
	Projects    []domain.Project
}
