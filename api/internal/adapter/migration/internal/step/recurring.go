package step

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func Recurring(
	step migrate.Step,
) (
	recurs migrate.Step,
) {
	step.Recurs = true
	return step
}
