package safemode

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Boot interface {
	Boot(
		ctx context.Context,
	) (
		blamed []extension.ID,
		err error,
	)
}
