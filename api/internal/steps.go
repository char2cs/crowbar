package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/app"
	domainagent "github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

func (c *Container) buildSteps() []stack.Step {
	return []stack.Step{
		{Name: "adapter", Open: stack.Plain(openAdapter)},
		{Name: "bus", Open: stack.Plain(openBus)},
		{Name: "repositories", Open: openRepositories},
		{Name: "workbench", Open: stack.Plain(openWorkbench)},
		{Name: "mcp", Open: stack.Plain(openMCP)},
		{Name: "registry", Open: stack.Plain(openRegistry)},
		{Name: "toolset", Open: stack.Plain(openToolset)},
		{Name: "hooks", Open: c.openHooks},
		{Name: "agent", Open: openAgent},
		{Name: "broker", Open: openBroker},
		{Name: "wasm", Open: openWasm},
		{Name: "extension", Open: openExtension},
		{Name: "migrate", Open: openMigrate},
		{Name: "app", Open: openApp},
		{Name: "reconcile", Open: runReconcile},
		{Name: "hub", Open: c.openHub},
		{Name: "api", Open: stack.Plain(c.openAPI)},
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
		Runs:             agents.Runs(),
		Tree:             in.App.Usecases.Folders.Reader,
		ExtensionThreads: agents.ExtensionThreads(),
		OperationLister:  in.App.Usecases.OperationReader,
		OperationReader:  in.Repos.OperationReader,
		SpaceLister:      in.Repos.SpaceReader,
		FileRoots:        domainagent.NewRoots(in.Repos.SpaceReader),
		DocumentAdmitter: in.App.Access.DocumentAdmitter,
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
	idempotency, err := adapterstore.NewIdempotencyStore(in.Adapters.Store(adapter.Client), e.Clock)
	if err != nil {
		return stack.Layers{}, nil, fmt.Errorf("idempotency: %w", err)
	}
	c.api = crowbarapi.New(apiUseCases(in.App.Usecases), apiAccess(in.App.Access), c.hub, crowbarapi.Options{
		Exposure:           e.Exposure,
		Catalogue:          extension.NewCatalogueSource(in.Extension),
		DeadLetters:        in.Agent.Runners(),
		Idempotency:        idempotency,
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
		Engines: &engine.Container{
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
	return in, func(context.Context) error {
		built.Close()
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
