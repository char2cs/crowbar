package mcpinject

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"
)

type Injection = mcpspec.Injection

type Injector = inject.Service

type RelayServers = relay.Servers

type Request = mcpspec.Request

type Shim = mcpspec.Shim
