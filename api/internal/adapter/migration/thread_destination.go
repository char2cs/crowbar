package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type ThreadDestination interface {
	Open(ctx context.Context, h home.Home) (ThreadSession, error)
}
