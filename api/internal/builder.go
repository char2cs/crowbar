package internal

import (
	"context"
	"io/fs"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type builder struct {
	cfg        rootOpts
	home       home.Home
	address    string
	exposure   *exposure.Exposure
	crowbarBin string
	clock      Clock
	logger     *slog.Logger
	perf       *perf.Ring

	adapters  *adapter.Container
	repos     *app.Repositories
	bus       *bus.Bus
	bench     engine.Workbench
	mcp       *mcp.Engine
	registry  *registry.Registry
	toolset   *toolset.Lister
	agent     *agent.Agent
	broker    *broker.Broker
	storage   *adapterextension.Storage
	wasm      *runtime.Wacogo
	extension *extension.Extension
	app       *app.Container
	api       *crowbarapi.Container
	hooks     *hooklistener.Listener
}

type step struct {
	name  string
	open  func(ctx context.Context) error
	close func(ctx context.Context) error
}

func (b *builder) steps(
	staticFS fs.FS,
) []step {
	return []step{
		{"adapter", b.openAdapter, b.closeAdapter},
		{"repositories", b.openRepositories, b.closeRepositories},
		{"bus", b.openBus, b.closeBus},
		{"workbench", b.openWorkbench, b.closeWorkbench},
		{"mcp", b.openMCP, nothing},
		{"registry", b.openRegistry, nothing},
		{"toolset", b.openToolset, nothing},
		{"agent", b.openAgent, b.closeAgent},
		{"extension", b.openExtension, b.closeExtension},
		{"app", b.openApp, b.closeApp},
		{"reconcile", b.runReconcile, nothing},
		{"api", func(ctx context.Context) error { return b.openAPI(ctx, staticFS) }, nothing},
		{"hooks", b.openHooks, b.closeHooks},
	}
}

func nothing(
	context.Context,
) error {
	return nil
}
