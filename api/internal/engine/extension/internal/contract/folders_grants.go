package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type FoldersGrants interface {
	CoversPath(
		ctx context.Context,
		owner domain.ExtensionID,
		path string,
	) bool
}
