package theme

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type accessor struct {
	engine HostTheme
}

func New(
	engine HostTheme,
) Theme {
	return accessor{engine: engine}
}

func (t accessor) Get(
	ctx context.Context,
) (
	terminalview.ThemeView,
	error,
) {
	theme, err := t.engine.HostTheme(ctx)
	if err != nil {
		return terminalview.ThemeView{}, err
	}
	return themeViewOf(theme), nil
}

func (t accessor) Set(
	ctx context.Context,
	value terminalview.ThemeView,
) error {
	return t.engine.SetHostTheme(ctx, themeOf(value))
}

func themeOf(
	source terminalview.ThemeView,
) terminal.Theme {
	return terminal.Theme{
		Background: source.Background,
		Foreground: source.Foreground,
	}
}

func themeViewOf(
	source terminal.Theme,
) terminalview.ThemeView {
	return terminalview.ThemeView{
		Background: source.Background,
		Foreground: source.Foreground,
	}
}
