package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Counter interface {
	Count(
		ctx context.Context,
		owner domain.ExtensionID,
		class Class,
	) (
		int,
		error,
	)
}
