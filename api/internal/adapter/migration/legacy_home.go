package migration

type LegacyHome struct {
	Nodes       []legacyNode
	Folders     []legacyTreeFolder
	Chats       []LegacyChat
	UnreadChats []string
	Workspaces  []legacyWorkspace
	Repos       []legacyRepository
	Projects    []legacyProject
}
