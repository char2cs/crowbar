package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type FoldersAllocations interface {
	Allocated(
		ctx context.Context,
		owner domain.ExtensionID,
		space string,
		path string,
	) (
		allocated bool,
		err error,
	)
}
