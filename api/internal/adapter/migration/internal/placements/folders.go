package placements

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
)

type Folders interface {
	Folders(ctx context.Context) ([]node.Folder, error)
}
