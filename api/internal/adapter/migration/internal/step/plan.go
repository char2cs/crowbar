package step

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

type PlanFunc func(ctx context.Context, env migratestep.Env) (change.Plan, error)
