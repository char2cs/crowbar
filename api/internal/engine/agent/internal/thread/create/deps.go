package create

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/contract"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Records     *store.Store
	Placement   port.Placement
	Owners      port.PlacementOwner
	Footers     contract.Footers
	Roots       contract.Roots
	Permissions contract.Permissions
	Providers   contract.Providers
	Now         func() time.Time
}
