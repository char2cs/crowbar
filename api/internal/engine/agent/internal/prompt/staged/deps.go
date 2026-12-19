package staged

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Holds      *hold.Holds
	Ledger     port.Ledger
	Records    store.Records
	Selections store.Selections
	Agents     capability.Agents
	Offers     capability.Offers
	Guard      *guard.Guard
}
