package migratorport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ExportMigrateSwap interface {
	Restore(
		ctx context.Context,
		extension extension.ID,
	) (
		restored bool,
		err error,
	)
}
