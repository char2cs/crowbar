package carry

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/control"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type DisplacerDeps struct {
	Ledger   port.Ledger
	Runners  live.Runners
	Order    live.Order
	Quit     control.Displacer
	Guard    *guard.Guard
	Resolver *delivery.Resolver
}
