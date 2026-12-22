package migration

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

type corpusChatSpec struct {
	Workspace     legacy.Workspace
	Tree          string
	ParentID      string
	Type          string
	OwnsWorkspace bool
	Surface       string
	Provider      string
	Attachment    bool
	Relay         bool
}
