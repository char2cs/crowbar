package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type Theme interface {
	Get(
		ctx context.Context,
	) (
		workbench.Theme,
		error,
	)
	Set(
		ctx context.Context,
		theme workbench.Theme,
	) error
}
