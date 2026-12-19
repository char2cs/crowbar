package decoration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Counter interface {
	Count(
		ctx context.Context,
		owner extension.ID,
		class Class,
	) (
		int,
		error,
	)
}
