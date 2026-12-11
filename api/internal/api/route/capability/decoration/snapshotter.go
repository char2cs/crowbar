package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Snapshotter interface {
	Snapshot(ctx context.Context, spaceID string) (model.DecorationSnapshotView, error)
}
