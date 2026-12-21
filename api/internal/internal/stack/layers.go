package stack

import (
	"os"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type Layers struct {
	Adapters  *adapter.Container
	Repos     *app.Repositories
	Bus       *bus.Bus
	Bench     engine.Workbench
	Sessions  terminal.StoreWriter[terminal.StoreSession]
	Mcp       *mcp.Engine
	Registry  *registry.Registry
	Toolset   *toolset.Lister
	Agent     *agent.Agent
	State     *os.Root
	Broker    broker.Broker
	Wasm      *runtime.Engine
	Storage   *adapterextension.Storage
	Extension extension.Extension
	Stores    wire.Stores
	App       *app.Container
}
