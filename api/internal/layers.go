package internal

import (
	"os"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/api/stream"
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

type layers struct {
	adapters  *adapter.Container
	repos     *app.Repositories
	bus       *bus.Bus
	bench     engine.Workbench
	sessions  terminal.StoreWriter[terminal.StoreSession]
	mcp       *mcp.Engine
	registry  *registry.Registry
	toolset   *toolset.Lister
	hooks     *hooklistener.Listener
	agent     *agent.Agent
	state     *os.Root
	broker    *broker.Broker
	wasm      *runtime.Wacogo
	storage   *adapterextension.Storage
	extension *extension.Extension
	stores    wire.Stores
	app       *app.Container
	hub       *stream.Hub
	api       *crowbarapi.Container
}
