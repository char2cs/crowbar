package migrator

import (
	"context"
)

type Run interface {
	Migrate(
		ctx context.Context,
		request ExportMigrateRequest,
	) (
		restored bool,
		err error,
	)
}
