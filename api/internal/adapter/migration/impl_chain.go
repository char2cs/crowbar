package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func chainImpls(
	impls ...migrate.Impl,
) (
	chained migrate.Impl,
) {
	return migrate.Impl{Apply: func(
		ctx context.Context,
		env migrate.Env,
		cp *migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		return applyChain(ctx, env, cp, impls)
	}}
}

func applyChain(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
	impls []migrate.Impl,
) (
	total migrate.Counts,
	err error,
) {
	total = migrate.Counts{}
	for _, impl := range impls {
		counts, applyErr := impl.Apply(ctx, env, cp)
		if applyErr != nil {
			return nil, applyErr
		}
		total.Add(counts)
	}
	return total, nil
}
