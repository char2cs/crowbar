package migratorport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ExportMigrateStorage interface {
	Transact(
		ctx context.Context,
		extension extension.ID,
		run func(ctx context.Context) error,
	) error
}
