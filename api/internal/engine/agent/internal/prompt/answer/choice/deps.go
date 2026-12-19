package choice

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Desk    Desk
	Records store.Records
	Runners live.Runners
	Ledger  port.Ledger
	Agents  port.HookAgents
}
