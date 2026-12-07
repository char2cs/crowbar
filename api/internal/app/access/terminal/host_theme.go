package terminal

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type HostTheme interface {
	HostTheme(
		ctx context.Context,
	) (
		workbench.Theme,
		error,
	)
	SetHostTheme(
		ctx context.Context,
		theme workbench.Theme,
	) error
}
