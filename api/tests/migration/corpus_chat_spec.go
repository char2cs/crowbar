package migration

import "github.com/char2cs/crowbar/api/internal/domain"

type corpusChatSpec struct {
	Workspace     domain.Workspace
	Tree          string
	ParentID      string
	Type          domain.ChatType
	OwnsWorkspace bool
	Surface       string
	Provider      string
	Attachment    bool
	Relay         bool
}
