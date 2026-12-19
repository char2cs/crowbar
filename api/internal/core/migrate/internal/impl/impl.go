package impl

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/checkpoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

type Impl struct {
	Apply  func(ctx context.Context, env step.Env, cp *checkpoint.Checkpoints) (count.Counts, error)
	Verify func(ctx context.Context, env step.Env) error
}
