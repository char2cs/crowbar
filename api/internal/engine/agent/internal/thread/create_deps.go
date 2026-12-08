package thread

import (
	"database/sql"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type CreateDeps struct {
	DB          *sql.DB
	Records     *RecordStore
	Running     *LiveRunning
	Placement   port.Placement
	Ledger      port.Ledger
	Footers     CreateFooters
	Roots       CreateRoots
	Permissions SettingsPermissions
	Prompts     StartPrompts
	Subtree     DeleteSubtree
	Stopper     DeleteStopper
	Operations  RecoverOperations
	Runners     RenameRunners
	Now         func() time.Time
}
