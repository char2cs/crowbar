package check

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/option"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
)

func Pending(
	ctx context.Context,
	env step.Env,
	pending []step.Step,
	v view.View,
	opts option.Options,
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
