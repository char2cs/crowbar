package folderport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Allocations interface {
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
