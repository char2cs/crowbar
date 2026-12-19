package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Source interface {
	Snapshot(ctx context.Context, h home.Home) (snapshot.Snapshot, error)
}
