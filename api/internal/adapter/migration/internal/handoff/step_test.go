package handoff_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestHandoffImpl_StoresEveryRecordKindTogether(t *testing.T) {
	run := RunHandoff(t, handoffcorpus.HandoffCase{
		Workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: handoffcorpus.LockHeld()}},
		Chats:      []tree.Chat{{ID: "c1", Workspace: "w1"}},
		Ledgers:    handoffcorpus.LedgerFake{"c1": {handoffcorpus.MoveRow(t, "feat", "abc", "")}},
		Viewed:     `{"w1":{"a.go":"s"}}`,
	})

	handoffcorpus.RequireHandoff(t, run, map[string]string{
		"locks/repo:/repo/wt:/wt/a":   `{"lockOverride":true}`,
		"review/repo:/repo/wt:/wt/a":  `{"a.go":"s"}`,
		"move/repo:/repo/wt:/wt/a/c1": `{"threadId":"c1","branch":"feat","base":"abc"}`,
	}, migratetally.Counts{"lock-overrides": 1, "viewed-marks": 1, "pending-moves": 1})
}

func TestHandoffImpl_FailsWhenTheStoreRefuses(t *testing.T) {
	run := RunHandoff(t, handoffcorpus.HandoffCase{
		Workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: handoffcorpus.LockHeld()}},
		FailOn:     "locks/repo:/repo/wt:/wt/a",
	})

	require.ErrorIs(t, run.Err, handoffcorpus.ErrPut)
}

func handoffRoutine(
	records interface {
		Workspaces(ctx context.Context) ([]legacy.Workspace, error)
		Repos(ctx context.Context) ([]legacy.Repository, error)
	},
	placements interface {
		Chats(ctx context.Context) ([]tree.Chat, []string, error)
	},
	ledger handoffrecord.Ledger,
	store interface {
		Put(
			ctx context.Context,
			key string,
			value []byte,
		) error
	},
) apply.Routine {
	return handoff.Impl(handoff.Sources{Records: records, Placements: placements, Ledger: ledger, Store: store})
}

func RunHandoff(
	t *testing.T,
	c handoffcorpus.HandoffCase,
) handoffcorpus.HandoffRun {
	t.Helper()
	return handoffcorpus.RunHandoff(t, c, handoffRoutine)
}
