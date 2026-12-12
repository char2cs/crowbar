package internal

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

type hookPublisher struct {
	home string
}

func (p hookPublisher) Publish(
	url string,
) error {
	return hookurl.Publish(p.home, url)
}

func (b *builder) openAdapter(
	context.Context,
) (
	err error,
) {
	b.adapters, err = adapter.New(adapter.WithHomeDir(b.home.Root()), adapter.WithClock(b.clock.Now))
	return err
}

func (b *builder) closeAdapter(
	context.Context,
) error {
	return b.adapters.Close()
}

func (b *builder) openRepositories(
	ctx context.Context,
) (
	err error,
) {
	b.repos, err = app.NewRepositories(ctx, b.adapters, b.clock)
	return err
}

func (b *builder) closeRepositories(
	context.Context,
) error {
	b.repos.Close()
	return nil
}

func (b *builder) openBus(
	context.Context,
) error {
	b.bus = buildBus(b.adapters, b.repos, b.clock)
	return nil
}

func (b *builder) closeBus(
	context.Context,
) error {
	return b.bus.Close()
}

func (b *builder) openWorkbench(
	context.Context,
) (
	err error,
) {
	b.bench, err = buildWorkbench(b.adapters, b.bus, b.clock)
	return err
}

func (b *builder) closeWorkbench(
	ctx context.Context,
) error {
	b.bench.Close(ctx)
	return nil
}

func (b *builder) openMCP(
	context.Context,
) error {
	b.mcp = mcp.New(metadata.GetVersion())
	return nil
}

func (b *builder) closeAgent(
	ctx context.Context,
) error {
	return b.agent.Shutdown(ctx)
}

func (b *builder) closeExtension(
	ctx context.Context,
) error {
	return errors.Join(b.extension.Shutdown(ctx), b.wasm.Close(ctx))
}

func (b *builder) openApp(
	context.Context,
) (
	err error,
) {
	b.app, err = app.New(app.Inputs{
		Repositories: b.repos,
		Engines: &engine.Container{
			Agents: b.agent, Extensions: b.extension, Workbench: b.bench, MCP: b.mcp, Bus: b.bus,
		},
		Registry:    b.registry,
		Broker:      b.broker,
		Storage:     b.storage,
		Toolset:     b.toolset,
		Clock:       b.clock,
		Identifiers: idGenerator{},
		Files:       osPaths{},
		Home:        b.home.Root(),
		StateRoot:   b.home.State(),
	})
	return err
}

func (b *builder) closeApp(
	context.Context,
) error {
	b.app.Close()
	return nil
}

func (b *builder) runReconcile(
	ctx context.Context,
) error {
	if err := b.app.Boot(ctx); err != nil {
		return err
	}
	return b.app.Start(ctx)
}

func (b *builder) openHooks(
	ctx context.Context,
) (
	err error,
) {
	b.hooks, err = hooklistener.Listen(ctx, b.api.Handler(), hookPublisher{home: b.home.Root()})
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return nil
}

func (b *builder) closeHooks(
	context.Context,
) error {
	return b.hooks.Close()
}
