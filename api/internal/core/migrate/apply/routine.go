package apply

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type Routine struct {
	Apply  func(ctx context.Context, env step.Env, cp *savepoint.Checkpoints) (tally.Counts, error)
	Verify func(ctx context.Context, env step.Env) error
}
