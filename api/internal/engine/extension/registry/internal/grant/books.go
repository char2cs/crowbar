package grant

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Books interface {
	FindByKey(
		ctx context.Context,
		id extension.ID,
	) (
		*Book,
		error,
	)
}
