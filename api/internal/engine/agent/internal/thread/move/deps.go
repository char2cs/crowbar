package move

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/contract"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Ledger    port.Ledger
	Placement port.Placement
	Records   *store.Store
	Roots     contract.Roots
}
