package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	StepChatLedger   = 6
	StepRetireLegacy = 10
)

const chatLedgerStepName = "chat-ledger"

func preOpenStep(
	number int,
	name string,
	from int,
	plan planFunc,
) (
	step migrate.Step,
) {
	return migrate.Step{
		Number: number,
		Name:   name,
		Phase:  migrate.PreOpen,
		From:   from,
		To:     legacyLayout,
		Plan:   plan,
	}
}

func recurring(
	step migrate.Step,
) (
	recurs migrate.Step,
) {
	step.Recurs = true
	return step
}

func staticPlan(
	fixed migrate.Plan,
) (
	plan planFunc,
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
