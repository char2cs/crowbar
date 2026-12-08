package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type PendingDestination interface {
	Open(ctx context.Context, h home.Home) (PendingSession, error)
}
