package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type DropDestination interface {
	Open(ctx context.Context, h home.Home) (DropSession, error)
}
