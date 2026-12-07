package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type SpaceSource interface {
	Snapshot(ctx context.Context, h home.Home) (LegacySnapshot, error)
}
