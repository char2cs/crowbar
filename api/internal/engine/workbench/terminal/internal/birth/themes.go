package birth

import (
	"context"

	themerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/theme"
)

type Themes interface {
	Get(
		ctx context.Context,
	) (
		themerow.Row,
		bool,
		error,
	)
}
