package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type exclusivePool struct {
	instances pool.Pool
}

func NewPool(
	instances pool.Pool,
) migratorport.ExportMigratePool {
	return exclusivePool{instances: instances}
}

func (m exclusivePool) Exclusive(
	ctx context.Context,
	_ extension.ID,
	run func(ctx context.Context) error,
) error {
	return m.instances.Excluder.Exclusive(ctx, run)
}
