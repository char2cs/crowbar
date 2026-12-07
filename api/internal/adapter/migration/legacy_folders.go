package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type LegacyFolders interface {
	Folders(ctx context.Context) ([]tree.Folder, error)
}
