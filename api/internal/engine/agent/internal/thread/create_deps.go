package thread

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type CreateDeps struct {
	Records     *RecordStore
	Running     *LiveRunning
	Placement   port.Placement
	Owners      port.PlacementOwner
	Ledger      port.Ledger
	Footers     CreateFooters
	Roots       CreateRoots
	Permissions SettingsPermissions
	Providers   CreateProviders
	Prompts     StartPrompts
	Subtree     DeleteSubtree
	Stopper     DeleteStopper
	Operations  RecoverOperations
	Runners     RenameRunners
	Now         func() time.Time
}
