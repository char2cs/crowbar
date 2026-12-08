package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ExportMigrateSwap interface {
	Restore(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		restored bool,
		err error,
	)
}
