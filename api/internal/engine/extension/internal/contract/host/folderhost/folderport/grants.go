package folderport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Grants interface {
	CoversPath(
		ctx context.Context,
		owner domain.ExtensionID,
		path string,
	) bool
}
