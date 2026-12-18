package step

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func Static(
	fixed migrate.Plan,
) (
	plan PlanFunc,
) {
	return func(
		context.Context,
		migrate.Env,
	) (
		migrate.Plan,
		error,
	) {
		return fixed, nil
	}
}
