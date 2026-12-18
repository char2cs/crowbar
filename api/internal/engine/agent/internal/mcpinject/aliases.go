package mcpinject

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/server"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"
)

type Injection = spec.Injection

type Injector = inject.Injector

type Listener = server.Listener

type RelayBindings = relay.RelayBindings

type RelayServers = relay.RelayServers

type Request = spec.Request

type ToolSwitch = server.ToolSwitch

type Wires = server.Wires
