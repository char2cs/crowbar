package check

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/view"
)

func Plans(
	ctx context.Context,
	env step.Env,
	pending []step.Step,
	v view.View,
) (
	plans []change.Plan,
	err error,
) {
	plans = make([]change.Plan, 0, len(pending))
	for _, s := range pending {
		env.Earlier, env.Notes = v.Checkpoints(s.Number, s.Name), v.Notes(s.Number, s.Name)
		plan, err := s.Plan(ctx, env)
		if halt.Interrupted(ctx, err) {
			return nil, err
		}
		if err != nil {
			return nil, &halt.Fault{Reason: halt.PlanFailed, Step: s, Cause: err}
		}
		plans = append(plans, plan)
	}
	return plans, nil
}
