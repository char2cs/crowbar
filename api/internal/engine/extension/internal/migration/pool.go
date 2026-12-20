package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type Pool struct {
	Instances pool.Pool
}

func (m Pool) Exclusive(
	ctx context.Context,
	_ extension.ID,
	run func(ctx context.Context) error,
) error {
	return m.Instances.Excluder.Exclusive(ctx, run)
}
