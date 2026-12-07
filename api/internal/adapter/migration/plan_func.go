package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type planFunc func(ctx context.Context, env migrate.Env) (migrate.Plan, error)
