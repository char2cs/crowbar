package step

import (
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func Recurring(
	step migratestep.Step,
) (
	recurs migratestep.Step,
) {
	step.Recurs = true
	return step
}
