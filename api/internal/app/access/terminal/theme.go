package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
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
		theme model.TerminalThemeView,
	) error
}
