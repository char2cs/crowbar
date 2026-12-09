package agent

import (
	"database/sql"
	"time"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Ports struct {
	Home               string
	DB                 *sql.DB
	Events             asynxModels.Store
	Snapshots          asynxModels.SnapshotStore
	Emitter            port.Emitter
	Placement          port.Placement
	Ledger             port.Ledger
	Footers            port.FolderFooters
	Roots              port.SpaceRoots
	Subtrees           port.ThreadSubtrees
	PermissionDefaults port.Store[domain.AgentPermissionDefault, string]
	Now                func() time.Time
}
