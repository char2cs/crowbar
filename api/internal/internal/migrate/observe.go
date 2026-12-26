package migrate

import (
	"context"
	"fmt"

	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Observe(
	hook func(string),
	impls migrateapply.Routines,
) (
	observed migrateapply.Routines,
) {
	if hook == nil {
		return impls
	}
	observed = make(migrateapply.Routines, len(impls))
	for number, impl := range impls {
		observed[number] = observedImpl(hook, number, impl)
	}
	return observed
}

func observedImpl(
	hook func(string),
	number int,
	impl migrateapply.Routine,
) migrateapply.Routine {
	apply := impl.Apply
	impl.Apply = func(
		ctx context.Context,
		env step.Env,
		cp *savepoint.Checkpoints,
	) (
		tally.Counts,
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
