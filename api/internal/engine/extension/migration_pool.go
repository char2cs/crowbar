package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type migrationPool struct {
	instances *pool.Pool
}

func (m migrationPool) Exclusive(
	ctx context.Context,
	_ extension.ID,
	run func(ctx context.Context) error,
) error {
	return m.instances.Exclusive(ctx, run)
}
