package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
)

type Access interface {
	Snapshot(
		ctx context.Context,
		spaceID string,
	) (
		view decorationview.SnapshotView,
		err error,
	)
}
