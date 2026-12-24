package reprovisioning

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

type Folders interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
}
