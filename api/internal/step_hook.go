package internal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func observeSteps(
	hook func(string),
	impls migrate.Impls,
) (
	observed migrate.Impls,
) {
	if hook == nil {
		return impls
	}
	observed = make(migrate.Impls, len(impls))
	for number, impl := range impls {
		observed[number] = observedImpl(hook, number, impl)
	}
	return observed
}

func observedImpl(
	hook func(string),
	number int,
	impl migrate.Impl,
) migrate.Impl {
	apply := impl.Apply
	impl.Apply = func(
		ctx context.Context,
		env migrate.Env,
		cp *migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		counts, err := apply(ctx, env, cp)
		if err == nil {
			hook(fmt.Sprintf("migrate step %d", number))
		}
		return counts, err
	}
	return impl
}
