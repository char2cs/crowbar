package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
)

type Snapshotter interface {
	Snapshot(ctx context.Context, spaceID string) (decorationview.SnapshotView, error)
}
