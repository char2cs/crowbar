package preflight

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func Pending(
	ctx context.Context,
	env step.Env,
	pending []step.Step,
	v outcome.View,
	opts apply.Options,
) (
	plans []change.Plan,
	due Due,
	err error,
) {
	plans, err = Plans(ctx, env, pending, v)
	if err != nil {
		return nil, Due{}, err
	}
	due, err = DueBackup(env.Home, v, opts.FreeBytes, pending, plans)
	if err != nil {
		return nil, Due{}, err
	}
	return plans, due, nil
}
