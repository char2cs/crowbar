package catalog

import (
	"context"

	steppkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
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
	step migrate.Step,
) {
	return importStepWith(number, name, importPlan(subject, backsUp))
}

func importStepWith(
	number int,
	name string,
	plan steppkg.PlanFunc,
) (
	step migrate.Step,
) {
	return migrate.Step{
		Number: number,
		Name:   name,
		Phase:  migrate.PostOpen,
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
		env migrate.Env,
	) (
		migrate.Plan,
		error,
	) {
		present, err := viewdb.Present(env.Home)
		if err != nil || !present {
			return migrate.Plan{}, err
		}
		return migrate.Plan{
			Actions:       []migrate.Action{{Kind: migrate.Convert, Subject: subject, Count: migrate.Unknown}},
			RewritesState: true,
			BacksUp:       backsUp,
		}, nil
	}
}
