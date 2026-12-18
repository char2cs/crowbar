package migrator

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Swap interface {
	Restore(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		restored bool,
		err error,
	)
}
