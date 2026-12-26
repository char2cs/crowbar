package migratorport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ExportMigratePool interface {
	Exclusive(
		ctx context.Context,
		extension extension.ID,
		run func(ctx context.Context) error,
	) error
}
