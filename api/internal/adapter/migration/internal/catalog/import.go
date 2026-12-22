package catalog

import (
	"context"

	steppkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func ImportSteps() (
	numbers []int,
) {
	return []int{steppkg.Spaces, steppkg.Folders, steppkg.Threads, steppkg.SplitViewDB, steppkg.ThreadData, steppkg.HandOff, steppkg.Drop}
}

func importStepOf(
	number int,
	name string,
	subject string,
	backsUp []string,
) (
	step migratestep.Step,
) {
	return importStepWith(number, name, importPlan(subject, backsUp))
}

func importStepWith(
	number int,
	name string,
	plan steppkg.PlanFunc,
) (
	step migratestep.Step,
) {
	return migratestep.Step{
		Number: number,
		Name:   name,
		Phase:  migratestep.PostOpen,
		From:   steppkg.CurrentLayout,
		To:     steppkg.CurrentLayout,
		Plan:   plan,
	}
}

func importPlan(
	subject string,
	backsUp []string,
) (
	plan steppkg.PlanFunc,
) {
	return func(
		_ context.Context,
		env migratestep.Env,
	) (
		migratechange.Plan,
		error,
	) {
		present, err := viewdb.Present(env.Home)
		if err != nil || !present {
			return migratechange.Plan{}, err
		}
		return migratechange.Plan{
			Actions:       []migratechange.Action{{Kind: migratechange.Convert, Subject: subject, Count: migratechange.Unknown}},
			RewritesState: true,
			BacksUp:       backsUp,
		}, nil
	}
}
