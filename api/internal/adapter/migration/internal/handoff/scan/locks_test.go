package scan_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
)

func TestHandoffImpl_CarriesLocksAndStrategies(t *testing.T) {
	tests := map[string]struct {
		workspaces []legacy.Workspace
		want       map[string]string
		counts     migratetally.Counts
	}{
		"import-locked branch without override keeps its lock": {
			workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", RefName: "feat", CheckoutPath: "/wt/feat", Status: legacy.StatusLocked}},
			want:       map[string]string{"locks/repo:/repo/wt:/wt/feat": `{"lockOverride":true}`},
			counts:     migratetally.Counts{"lock-overrides": 1},
		},
		"explicit overrides are carried either way": {
			workspaces: []legacy.Workspace{
				{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: handoffcorpus.Released()},
				{ID: "w2", RepositoryID: "r1", CheckoutPath: "/wt/b", LockOverride: handoffcorpus.LockHeld(), Status: legacy.StatusLocked},
			},
			want: map[string]string{
				"locks/repo:/repo/wt:/wt/a": `{"lockOverride":false}`,
				"locks/repo:/repo/wt:/wt/b": `{"lockOverride":true}`,
			},
			counts: migratetally.Counts{"lock-overrides": 2},
		},
		"only non-default merge strategies are carried": {
			workspaces: []legacy.Workspace{
				{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", MergeStrategy: "squash"},
				{ID: "w2", RepositoryID: "r1", CheckoutPath: "/wt/b", MergeStrategy: legacy.MergeStrategyMerge},
				{ID: "w3", RepositoryID: "r1", CheckoutPath: "/wt/c"},
			},
			want:   map[string]string{"locks/repo:/repo/wt:/wt/a": `{"mergeStrategy":"squash"}`},
			counts: migratetally.Counts{"merge-strategies": 1},
		},
		"a lock and a strategy share one record": {
			workspaces: []legacy.Workspace{
				{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", Status: legacy.StatusLocked, MergeStrategy: "rebase"},
			},
			want:   map[string]string{"locks/repo:/repo/wt:/wt/a": `{"lockOverride":true,"mergeStrategy":"rebase"}`},
			counts: migratetally.Counts{"lock-overrides": 1, "merge-strategies": 1},
		},
		"a workspace with nothing to carry hands nothing": {
			workspaces: []legacy.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", Status: "new"}},
			want:       map[string]string{},
			counts:     migratetally.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := RunHandoff(t, handoffcorpus.HandoffCase{Workspaces: tc.workspaces})

			handoffcorpus.RequireHandoff(t, run, tc.want, tc.counts)
		})
	}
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
