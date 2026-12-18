package grant

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Books interface {
	FindByKey(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		*Book,
		error,
	)
}
