package folderport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type FoldersGrants interface {
	CoversPath(
		ctx context.Context,
		owner extension.ID,
		path string,
	) bool
}
