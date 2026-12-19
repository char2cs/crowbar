package step

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func PreOpen(
	number int,
	name string,
	from int,
	plan PlanFunc,
) (
	step migrate.Step,
) {
	return migrate.Step{
		Number: number,
		Name:   name,
		Phase:  migrate.PreOpen,
		From:   from,
		To:     LegacyLayout,
		Plan:   plan,
	}
}
