package migratetest

import (
	"context"

	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
)

type postOpenFunc func(
	ctx context.Context,
	impls migrateapply.Routines,
) error
