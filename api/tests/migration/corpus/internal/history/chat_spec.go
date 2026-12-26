package history

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

type ChatSpec struct {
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
