package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type purger interface {
	Purge(
		ctx context.Context,
		owner domain.ExtensionID,
	) error
}
