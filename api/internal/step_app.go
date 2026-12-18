package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app"
	"github.com/char2cs/crowbar/api/internal/engine"
)

func openApp(
	_ context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.app, err = app.New(app.Inputs{
		Repositories: in.repos,
		Engines: &engine.Container{
			Agents: in.agent, Extensions: in.extension, Workbench: in.bench, MCP: in.mcp, Bus: in.bus,
		},
		Registry:    in.registry,
		Broker:      in.broker,
		Storage:     in.storage,
		Toolset:     in.toolset,
		Clock:       e.clock,
		Identifiers: newIDGenerator(),
		Files:       newOSPaths(),
		Home:        e.home.Root(),
		StateRoot:   e.home.State(),
	})
	if err != nil {
		return layers{}, nil, err
	}
	built := in.app
	return in, func(context.Context) error {
		built.Close()
		return nil
	}, nil
}

func runReconcile(
	ctx context.Context,
	_ env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	if err = in.app.Boot(ctx); err != nil {
		return layers{}, nil, err
	}
	if err = in.app.Start(ctx); err != nil {
		return layers{}, nil, err
	}
	return in, nil, nil
}
