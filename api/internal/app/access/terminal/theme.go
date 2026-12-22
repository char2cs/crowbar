package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

type Theme interface {
	Get(
		ctx context.Context,
	) (
		terminalview.ThemeView,
		error,
	)
	Set(
		ctx context.Context,
		theme terminalview.ThemeView,
	) error
}
