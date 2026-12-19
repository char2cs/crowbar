package palette

import (
	"context"

	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/theme"
)

type Source interface {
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
