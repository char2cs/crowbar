package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type Pool struct {
	Instances *pool.Pool
}

func (m Pool) Exclusive(
	ctx context.Context,
	_ domain.ExtensionID,
	run func(ctx context.Context) error,
) error {
	return m.Instances.Exclusive(ctx, run)
}
