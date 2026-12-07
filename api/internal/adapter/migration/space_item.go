package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type spaceItem struct {
	key    string
	counts migrate.Counts
	put    func(ctx context.Context, session SpaceSession) error
}
