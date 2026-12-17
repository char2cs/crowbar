package migrate

import (
	"context"
)

type Impl struct {
	Apply  func(ctx context.Context, env Env, cp *Checkpoints) (Counts, error)
	Verify func(ctx context.Context, env Env) error
}
