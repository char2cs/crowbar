package settler

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Ledger    port.Ledger
	Sweep     port.LedgerSweep
	ByThread  func(threadID string) (model.Runner, bool)
	Launching func(runnerID string) bool
}
