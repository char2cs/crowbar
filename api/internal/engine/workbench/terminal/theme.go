package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
)

type Theme = palette.Theme

func (e *Engine) HostTheme(
	ctx context.Context,
) (
	Theme,
	error,
) {
	return e.host.Theme(ctx)
}

func (e *Engine) SetHostTheme(
	ctx context.Context,
	theme Theme,
) error {
	return e.host.SetTheme(ctx, theme)
}
