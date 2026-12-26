package snapshot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Source interface {
	Snapshot(ctx context.Context, h home.Home) (Snapshot, error)
}
