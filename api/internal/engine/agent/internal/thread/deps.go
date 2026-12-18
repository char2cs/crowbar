package thread

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/contract"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/recovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/remove"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/rename"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/start"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Records     *store.Store
	Running     *running.Running
	Placement   port.Placement
	Owners      port.PlacementOwner
	Ledger      port.Ledger
	Footers     contract.Footers
	Roots       contract.Roots
	Permissions contract.Permissions
	Providers   contract.Providers
	Prompts     start.Prompts
	Subtree     remove.Subtree
	Stopper     remove.Stopper
	Operations  recovery.Operations
	Runners     rename.Runners
	Now         func() time.Time
}
