package migration

type legacyNodeKind string

const (
	legacyNodeKindFolder    legacyNodeKind = "folder"
	legacyNodeKindRepo      legacyNodeKind = "repo"
	legacyNodeKindWorkspace legacyNodeKind = "workspace"
	legacyNodeKindChat      legacyNodeKind = "chat"
)
