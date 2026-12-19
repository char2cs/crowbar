package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
)

type Themer interface {
	Set(
		ctx context.Context,
		theme palette.Theme,
	) error
}
