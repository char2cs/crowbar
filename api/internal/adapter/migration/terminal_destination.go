package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type TerminalDestination interface {
	Open(ctx context.Context, h home.Home) (TerminalWriter, error)
}
