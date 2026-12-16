package migration

import (
	"context"
)

type LegacyFolders interface {
	Folders(ctx context.Context) ([]legacyTreeFolder, error)
}
