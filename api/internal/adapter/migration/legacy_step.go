package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	StepProjectHomes        = 1
	StepWorkspacePathsTable = 2
	StepChatTypes           = 3
	StepChatProviders       = 4
	StepHookDeliveries      = 5
	StepChatLedger          = 6
	StepRetireLegacy        = 10
)

const chatLedgerStepName = "chat-ledger"

func legacyNames() (
	names map[int]string,
) {
	return map[int]string{
		StepProjectHomes:        "project-homes",
		StepWorkspacePathsTable: "workspace-paths-table",
		StepChatTypes:           "chat-types",
		StepChatProviders:       "chat-providers-from-history",
		StepHookDeliveries:      "hook-deliveries",
	}
}

func legacySteps() (
	steps []migrate.Step,
) {
	return []migrate.Step{
		legacyStep(StepProjectHomes, migrate.PostOpen, legacyLayout, rewrites("projects without a home workspace")),
		legacyStep(StepWorkspacePathsTable, migrate.PreOpen, 0, planWorkspacePaths),
		legacyStep(StepChatTypes, migrate.PostOpen, legacyLayout, rewrites("chats minted before chat types existed")),
		legacyStep(StepChatProviders, migrate.PostOpen, legacyLayout, rewrites("chat providers their runner history disagrees with")),
		legacyStep(StepHookDeliveries, migrate.PostOpen, legacyLayout, deletes(".hook-deliveries directories")),
		recurring(preOpenStep(StepChatLedger, chatLedgerStepName, legacyLayout, Plan)),
		preOpenStep(StepLedgerLayout, "ledger-layout", 0, planLedgerLayout),
		recurring(preOpenStep(StepRetireLegacy, "retire-legacy", legacyLayout, planRetire)),
		preOpenStep(StepOwnerOnly, "owner-only", legacyLayout, planOwnerOnly),
		preOpenStep(StepCheckoutReach, "worktree-reach", legacyLayout, planCheckoutReach),
	}
}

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

func legacyStep(
	number int,
	phase migrate.Phase,
	layout int,
	plan planFunc,
) (
	step migrate.Step,
) {
	name := legacyNames()[number]
	return migrate.Step{
		Number: number,
		Name:   name,
		Phase:  phase,
		From:   layout,
		To:     layout,
		Plan:   adoptingPlan(name, plan),
	}
}

func adoptingPlan(
	name string,
	plan planFunc,
) (
	adopted planFunc,
) {
	return func(
		ctx context.Context,
		env migrate.Env,
	) (
		migrate.Plan,
		error,
	) {
		adopts, err := adopting(env.Home, name, env.Earlier.Done)
		if err != nil {
			return migrate.Plan{}, err
		}
		if !adopts {
			return plan(ctx, env)
		}
		return migrate.Plan{Actions: []migrate.Action{
			{Kind: migrate.Delete, Subject: markerSubject(name), Count: 1},
		}}, nil
	}
}

func rewrites(
	subject string,
) (
	plan planFunc,
) {
	return staticPlan(migrate.Plan{
		Actions:       []migrate.Action{{Kind: migrate.Convert, Subject: subject, Count: migrate.Unknown}},
		RewritesState: true,
	})
}

func deletes(
	subject string,
) (
	plan planFunc,
) {
	return staticPlan(migrate.Plan{
		Actions: []migrate.Action{{Kind: migrate.Delete, Subject: subject, Count: migrate.Unknown}},
	})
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
