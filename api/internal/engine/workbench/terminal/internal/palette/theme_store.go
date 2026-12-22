package palette

import (
	"context"

	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/theme"
)

type ThemeStore interface {
	Get(
		ctx context.Context,
	) (
		themerow.Row,
		bool,
		error,
	)
	Set(
		ctx context.Context,
		theme themerow.Row,
	) error
}
