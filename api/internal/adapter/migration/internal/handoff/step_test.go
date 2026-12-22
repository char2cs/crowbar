package handoff_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestHandoffImpl_StoresEveryRecordKindTogether(t *testing.T) {
	run := handofffix.RunHandoff(t, handofffix.HandoffCase{
		Workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: handofffix.LockHeld()}},
		Chats:      []chat.Chat{{ID: "c1", Workspace: "w1"}},
		Ledgers:    handofffix.LedgerFake{"c1": {handoffscanfix.MoveRow(t, "feat", "abc", "")}},
		Viewed:     `{"w1":{"a.go":"s"}}`,
	})

	handofffix.RequireHandoff(t, run, map[string]string{
		"locks/repo:/repo/wt:/wt/a":   `{"lockOverride":true}`,
		"review/repo:/repo/wt:/wt/a":  `{"a.go":"s"}`,
		"move/repo:/repo/wt:/wt/a/c1": `{"threadId":"c1","branch":"feat","base":"abc"}`,
	}, migratetally.Counts{"lock-overrides": 1, "viewed-marks": 1, "pending-moves": 1})
}

func TestHandoffImpl_FailsWhenTheStoreRefuses(t *testing.T) {
	run := handofffix.RunHandoff(t, handofffix.HandoffCase{
		Workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: handofffix.LockHeld()}},
		FailOn:     "locks/repo:/repo/wt:/wt/a",
	})

	require.ErrorIs(t, run.Err, handofffix.ErrPut)
}
