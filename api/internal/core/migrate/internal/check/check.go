package check

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func Pending(
	ctx context.Context,
	env step.Env,
	pending []step.Step,
	v view.View,
	opts setting.Options,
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
