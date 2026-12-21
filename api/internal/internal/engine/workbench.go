package engine

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter"
	rootengine "github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/search"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/option"
)

const searchResultLimit = 1000

func OpenWorkbench(
	e stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	in.Bench, in.Sessions, err = buildWorkbench(in.Adapters, in.Bus, e.Clock)
	if err != nil {
		return stack.Layers{}, nil, err
	}
	bench := in.Bench
	return in, func(ctx context.Context) error {
		bench.Close(ctx)
		return nil
	}, nil
}

func buildWorkbench(
	adapters *adapter.Container,
	events *bus.Bus,
	clock option.Clock,
) (
	bench rootengine.Workbench,
	sessions terminal.StoreWriter[terminal.StoreSession],
	err error,
) {
	db := adapters.Store(adapter.Terminal)
	profiles, err := data.OpenRows[terminal.StoreProfile](db)
	if err != nil {
		return bench, nil, err
	}
	themes, err := data.OpenRows[terminal.StoreTheme](db)
	if err != nil {
		return bench, nil, err
	}
	rows, err := data.OpenRows[terminal.StoreSession](db)
	if err != nil {
		return bench, nil, err
	}
	return rootengine.Workbench{
		File:   file.New(events),
		Search: search.New(file.DefaultExcludeNames(), searchResultLimit),
		Terminal: terminal.New(terminal.NewStoreProfiles(profiles), terminal.NewStoreProfiles(profiles), terminal.NewStoreThemes(themes), terminal.Options{
			Sessions: terminal.NewStoreSessions(rows, clock.Now),
			Home:     adapters.Home().Root(),
			Clock:    clock.Now,
			Limits:   terminal.DefaultLimits(),
		}),
		Browser: browser.New(),
		LSP:     lsp.New(events, nil),
	}, rows, nil
}
