package migratorport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ExportMigrateVersions interface {
	Migrate(
		ctx context.Context,
		extension extension.ID,
		version int,
		write func(native any) error,
	) error
}
