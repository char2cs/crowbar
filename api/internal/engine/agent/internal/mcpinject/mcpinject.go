package mcpinject

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func New(
	servers port.Servers,
	tools ToolSwitch,
	listener Listener,
	relays RelayServers,
	wires Wires,
) Injector {
	return inject.New(servers, tools.MCPEnabled, listener.URL, relays.Servers, relays.Bind, secret.Write, wires.Get)
}

func NewRelayBindings() RelayServers {
	return relay.NewBindings()
}

func SweepLeftovers(
	crowbarHome string,
	configFile string,
) error {
	return secret.SweepLeftovers(crowbarHome, configFile)
}
