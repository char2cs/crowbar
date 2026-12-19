package step

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type PlanFunc func(ctx context.Context, env migrate.Env) (migrate.Plan, error)
