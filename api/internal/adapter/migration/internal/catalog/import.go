package catalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func ImportSteps() (
	numbers []int,
) {
	return []int{Spaces, Folders, Threads, SplitViewDB, ThreadData, HandOff, Drop}
}

func importStepOf(
	number int,
	name string,
	subject string,
	backsUp []string,
) (
	built migratestep.Step,
) {
	return importStepWith(number, name, importPlan(subject, backsUp))
}

func importStepWith(
	number int,
	name string,
	plan func(context.Context, migratestep.Env) (migratechange.Plan, error),
) (
	built migratestep.Step,
) {
	return migratestep.Step{
		Number: number,
		Name:   name,
		Phase:  migratestep.PostOpen,
		From:   CurrentLayout,
		To:     CurrentLayout,
		Plan:   plan,
	}
}

func importPlan(
	subject string,
	backsUp []string,
) (
	plan func(context.Context, migratestep.Env) (migratechange.Plan, error),
) {
	return func(
		_ context.Context,
		env migratestep.Env,
	) (
		migratechange.Plan,
		error,
	) {
		present, err := location.Present(env.Home)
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
