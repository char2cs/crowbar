package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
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
	workbench.Theme,
	error,
) {
	return t.engine.HostTheme(ctx)
}

func (t themeAccess) Set(
	ctx context.Context,
	value workbench.Theme,
) error {
	return t.engine.SetHostTheme(ctx, value)
}
