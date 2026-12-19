package send

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/carry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
)

type Deps struct {
	Holds    *hold.Holds
	Records  store.Records
	Settling live.Settling
	Runners  live.Runners
	Agents   capability.Agents
	Guard    *guard.Guard
	Typed    *typed.Sender
	Relay    *relay.Sender
	Resolver *delivery.Resolver
	Carrier  *carry.Carrier
}
