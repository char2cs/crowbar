package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Chained(
	impls ...apply.Routine,
) (
	chained apply.Routine,
) {
	return apply.Routine{Apply: func(
		ctx context.Context,
		env step.Env,
		cp *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		return applyChain(ctx, env, cp, impls)
	}}
}

func applyChain(
	ctx context.Context,
	env step.Env,
	cp *savepoint.Checkpoints,
	impls []apply.Routine,
) (
	total tally.Counts,
	err error,
) {
	total = tally.Counts{}
	for _, impl := range impls {
		counts, applyErr := impl.Apply(ctx, env, cp)
		if applyErr != nil {
			return nil, applyErr
		}
		total.Add(counts)
	}
	return total, nil
}
