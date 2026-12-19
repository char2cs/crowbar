package revive

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/carry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
)

type Deps struct {
	Providers capability.Providers
	Agents    capability.Agents
	Runners   live.Runners
	Guard     *guard.Guard
	Resolver  *delivery.Resolver
	Carrier   *carry.Carrier
}
