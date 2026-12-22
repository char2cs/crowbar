package step

import (
	"context"

	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func Static(
	fixed migratechange.Plan,
) (
	plan PlanFunc,
) {
	return func(
		context.Context,
		migratestep.Env,
	) (
		migratechange.Plan,
		error,
	) {
		return fixed, nil
	}
}
