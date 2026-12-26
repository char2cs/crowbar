package catalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func PreOpen(
	number int,
	name string,
	from int,
	plan func(context.Context, migratestep.Env) (change.Plan, error),
) (
	step migratestep.Step,
) {
	return migratestep.Step{
		Number: number,
		Name:   name,
		Phase:  migratestep.PreOpen,
		From:   from,
		To:     LegacyLayout,
		Plan:   plan,
	}
}

func Recurring(
	step migratestep.Step,
) (
	recurs migratestep.Step,
) {
	step.Recurs = true
	return step
}

func Static(
	fixed change.Plan,
) (
	plan func(context.Context, migratestep.Env) (change.Plan, error),
) {
	return func(
		context.Context,
		migratestep.Env,
	) (
		change.Plan,
		error,
	) {
		return fixed, nil
	}
}
