package step

import (
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func PreOpen(
	number int,
	name string,
	from int,
	plan PlanFunc,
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
