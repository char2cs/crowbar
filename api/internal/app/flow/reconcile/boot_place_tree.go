package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type BootPlaceTree interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
}
