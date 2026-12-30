package internal

import (
	"context"
	"fmt"

	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/app"
	rootengine "github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/extension/view"
	"github.com/char2cs/crowbar/api/internal/internal/agent"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/engine"
	"github.com/char2cs/crowbar/api/internal/internal/event"
	"github.com/char2cs/crowbar/api/internal/internal/extension"
	stepmigrate "github.com/char2cs/crowbar/api/internal/internal/migrate"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

func (c *Container) buildSteps() []stack.Step {
	return []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "bus", Open: stack.Plain(event.OpenBus)},
		{Name: "repositories", Open: data.OpenRepositories},
		{Name: "workbench", Open: stack.Plain(engine.OpenWorkbench)},
		{Name: "mcp", Open: stack.Plain(engine.OpenMCP)},
		{Name: "registry", Open: stack.Plain(engine.OpenRegistry)},
		{Name: "toolset", Open: stack.Plain(engine.OpenToolset)},
		{Name: "hooks", Open: c.openHooks},
		{Name: "agent", Open: agent.Open},
		{Name: "broker", Open: engine.OpenBroker},
		{Name: "wasm", Open: engine.OpenWasm},
		{Name: "extension", Open: extension.Open},
		{Name: "migrate", Open: stepmigrate.Open},
		{Name: "terminals", Open: engine.RestoreTerminals},
		{Name: "app", Open: openApp},
		{Name: "reconcile", Open: runReconcile},
		{Name: "hub", Open: c.openHub},
		{Name: "api", Open: stack.Plain(c.openAPI)},
		{Name: "quit", Open: openQuit},
	}
}

func (c *Container) openHooks(
	ctx context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	c.hooks, err = hooklistener.Listen(ctx, e.Gate, hookPublisher{home: e.Home.Root()})
	if err != nil {
		return stack.Layers{}, nil, fmt.Errorf("listen: %w", err)
	}
	hooks := c.hooks
	return in, func(context.Context) error { return hooks.Close() }, nil
}

func (c *Container) openHub(
	ctx context.Context,
	_ stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	agents := in.Agent
	threads := in.App.Usecases.Threads
	c.hub, err = stream.NewHub(ctx, stream.Config{
		Bus:              in.Bus,
		Runs:             agents.Runs,
		Tree:             in.App.Usecases.Folders.Reader,
		ExtensionThreads: agents.ExtensionThreads,
		OperationLister:  in.App.Usecases.OperationReader,
		OperationReader:  in.Repos.Operation.Reader,
		SpaceLister:      in.Repos.Space.Reader,
		ThreadDirs:       agents.ThreadReader,
		SpaceRoots:       in.Repos.Folder.Agent.Roots,
		RowPlaces:        in.Repos.Folder.Access.Folders,
		ThreadFiles:      in.App.Access.FileViewer,
		SpaceFiles:       in.App.Access.SpaceFileViewer,
		RowFiles:         in.App.Access.RowFileViewer,
		DocumentAdmitter: in.App.Access.DocumentAdmitter,
		DocumentWatcher:  in.Bench.File,
		Diagnostics:      in.Bench.LSP,
		Threads:          threads,
	})
	if err != nil {
		return stack.Layers{}, nil, err
	}
	return in, nil, nil
}

func (c *Container) openAPI(
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	c.api = crowbarapi.New(apiUseCases(in.App.Usecases), apiAccess(in.App.Access), c.hub, crowbarapi.Options{
		Exposure:           e.Exposure,
		Catalogue:          view.NewCatalogueSource(in.Registry.Routing),
		DeadLetters:        in.Agent.Runners,
		Idempotency:        in.Repos.Answers,
		Logs:               e.Config.Logs,
		Perf:               e.Perf,
		StaticFS:           e.StaticFS,
		PreAuthReadTimeout: preAuthReadTimeout,
		Home:               e.Home.Root(),
		Version:            e.Version,
		Now:                e.Clock.Now,
	})
	return in, nil, nil
}

func openApp(
	_ context.Context,
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	in.App, err = app.New(app.Inputs{
		Repositories: in.Repos,
		Engines: &rootengine.Container{
			Agents: in.Agent, Extensions: in.Extension, Workbench: in.Bench, MCP: in.Mcp, Bus: in.Bus,
		},
		Registry:    in.Registry,
		Broker:      in.Broker,
		Storage:     in.Storage,
		Toolset:     in.Toolset,
		Clock:       e.Clock,
		Identifiers: system.NewIdentifiers(),
		Files:       system.NewPaths(),
		Home:        e.Home.Root(),
		StateRoot:   e.Home.State(),
	})
	if err != nil {
		return stack.Layers{}, nil, err
	}
	built := in.App
	return in, func(ctx context.Context) error {
		built.Close(ctx)
		return nil
	}, nil
}

func runReconcile(
	ctx context.Context,
	_ stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	if err = in.App.Boot(ctx); err != nil {
		return stack.Layers{}, nil, err
	}
	if err = in.App.Start(ctx); err != nil {
		return stack.Layers{}, nil, err
	}
	return in, nil, nil
}

func openQuit(
	_ context.Context,
	_ stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	layers := in
	return in, func(ctx context.Context) error {
		layers.App.Cancel()
		stopped := layers.Agent.Lifecycle.Shutdown(ctx)
		layers.Bench.Terminal.Shutdown(ctx)
		return stopped
	}, nil
}
