package migration

type corpusChatSpec struct {
	Workspace     legacyWorkspace
	Tree          string
	ParentID      string
	Type          string
	OwnsWorkspace bool
	Surface       string
	Provider      string
	Attachment    bool
	Relay         bool
}
