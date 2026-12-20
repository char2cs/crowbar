package internal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/engine"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/search"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	"github.com/char2cs/crowbar/api/internal/option"
)

const searchResultLimit = 1000

func openWorkbench(
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	in.bench, in.sessions, err = buildWorkbench(in.adapters, in.bus, e.clock)
	if err != nil {
		return layers{}, nil, err
	}
	bench := in.bench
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
	bench engine.Workbench,
	sessions terminal.StoreWriter[terminal.StoreSession],
	err error,
) {
	db := adapters.Store(adapter.Terminal)
	profiles, err := openRows[terminal.StoreProfile](db)
	if err != nil {
		return bench, nil, err
	}
	themes, err := openRows[terminal.StoreTheme](db)
	if err != nil {
		return bench, nil, err
	}
	rows, err := openRows[terminal.StoreSession](db)
	if err != nil {
		return bench, nil, err
	}
	return engine.Workbench{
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
