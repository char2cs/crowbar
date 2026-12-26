package theme

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type HostTheme interface {
	HostTheme(
		ctx context.Context,
	) (
		terminal.Theme,
		error,
	)
	SetHostTheme(
		ctx context.Context,
		theme terminal.Theme,
	) error
}
