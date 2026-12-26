package folderport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type FoldersAllocations interface {
	Allocated(
		ctx context.Context,
		owner extension.ID,
		space string,
		path string,
	) (
		allocated bool,
		err error,
	)
}
