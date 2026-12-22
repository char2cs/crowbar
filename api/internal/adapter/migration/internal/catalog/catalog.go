package catalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func Steps(
	chatLedger func(context.Context, migratestep.Env) (change.Plan, error),
	retireLegacy func(context.Context, migratestep.Env) (change.Plan, error),
	ownerOnly func(context.Context, migratestep.Env) (change.Plan, error),
	splitViewDB func(context.Context, migratestep.Env) (change.Plan, error),
) (
	catalog []migratestep.Step,
) {
	return []migratestep.Step{
		{
			Number: LedgerLayout,
			Name:   "ledger-layout",
			Phase:  migratestep.PreOpen,
			From:   0,
			To:     LegacyLayout,
			Plan:   PlanLedgerLayout,
		},
		Recurring(PreOpen(ChatLedger, ChatLedgerName, LegacyLayout, chatLedger)),
		Recurring(PreOpen(RetireLegacy, "retire-legacy", LegacyLayout, retireLegacy)),
		PreOpen(OwnerOnly, "owner-only", LegacyLayout, ownerOnly),
		importStepOf(Spaces, "spaces", "projects → spaces", shellFiles()),
		importStepOf(Folders, "folders", "repos and workspaces → owned folders", nil),
		importStepOf(Threads, "threads", "chats → threads and placements", nil),
		importStepWith(SplitViewDB, "split-view-db", splitViewDB),
		importStepOf(ThreadData, "thread-data", "chats/<id> and terminal buffers → threads/<id>", threadFiles()),
		importStepOf(HandOff, "hand-off", "git facts → hand-off records for owner git", nil),
		importStepOf(Drop, "drop", "git-only fields and review tables dropped", nil),
		{
			Number: Layout,
			Name:   "layout",
			Phase:  migratestep.PreOpen,
			From:   LegacyLayout,
			To:     CurrentLayout,
			Plan:   Static(change.Plan{}),
		},
	}
}
