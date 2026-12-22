package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

type themeAccess struct {
	engine HostTheme
}

func NewTheme(
	engine HostTheme,
) Theme {
	return themeAccess{engine: engine}
}

func (t themeAccess) Get(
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

func (t themeAccess) Set(
	ctx context.Context,
	value terminalview.ThemeView,
) error {
	return t.engine.SetHostTheme(ctx, themeOf(value))
}
