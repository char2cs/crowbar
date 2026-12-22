package catalog

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/narrow"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/retire"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func Steps() (
	catalog []migratestep.Step,
) {
	return []migratestep.Step{
		{
			Number: step.LedgerLayout,
			Name:   "ledger-layout",
			Phase:  migratestep.PreOpen,
			From:   0,
			To:     step.LegacyLayout,
			Plan:   PlanLedgerLayout,
		},
		step.Recurring(step.PreOpen(step.ChatLedger, step.ChatLedgerName, step.LegacyLayout, chatledger.Plan)),
		step.Recurring(step.PreOpen(step.RetireLegacy, "retire-legacy", step.LegacyLayout, retire.Plan)),
		step.PreOpen(step.OwnerOnly, "owner-only", step.LegacyLayout, narrow.Plan),
		importStepOf(step.Spaces, "spaces", "projects → spaces", shellFiles()),
		importStepOf(step.Folders, "folders", "repos and workspaces → owned folders", nil),
		importStepOf(step.Threads, "threads", "chats → threads and placements", nil),
		importStepWith(step.SplitViewDB, "split-view-db", split.Plan),
		importStepOf(step.ThreadData, "thread-data", "chats/<id> and terminal buffers → threads/<id>", threadFiles()),
		importStepOf(step.HandOff, "hand-off", "git facts → hand-off records for owner git", nil),
		importStepOf(step.Drop, "drop", "git-only fields and review tables dropped", nil),
		{
			Number: step.Layout,
			Name:   "layout",
			Phase:  migratestep.PreOpen,
			From:   step.LegacyLayout,
			To:     step.CurrentLayout,
			Plan:   step.Static(change.Plan{}),
		},
	}
}
