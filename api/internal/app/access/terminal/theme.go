package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type Theme interface {
	Get(
		ctx context.Context,
	) (
		model.TerminalThemeView,
		error,
	)
	Set(
		ctx context.Context,
		theme workbench.Theme,
	) error
}
