package settler

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Ledger    ledger.Ledger
	Sweep     ledger.Sweep
	ByThread  func(threadID string) (model.Runner, bool)
	Launching func(runnerID string) bool
}
