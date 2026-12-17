package migratetest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type postOpenFunc func(
	ctx context.Context,
	impls migrate.Impls,
) error
