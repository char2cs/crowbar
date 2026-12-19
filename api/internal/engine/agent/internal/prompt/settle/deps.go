package settle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Ledger   port.Ledger
	Sweep    port.LedgerSweep
	Runners  live.Runners
	Launches live.Launches
}
