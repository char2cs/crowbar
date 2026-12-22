package handoffscan_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestHandoffImpl_CarriesLocksAndStrategies(t *testing.T) {
	tests := map[string]struct {
		workspaces []workspace.Workspace
		want       map[string]string
		counts     migratetally.Counts
	}{
		"import-locked branch without override keeps its lock": {
			workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", RefName: "feat", CheckoutPath: "/wt/feat", Status: workspace.StatusLocked}},
			want:       map[string]string{"locks/repo:/repo/wt:/wt/feat": `{"lockOverride":true}`},
			counts:     migratetally.Counts{"lock-overrides": 1},
		},
		"explicit overrides are carried either way": {
			workspaces: []workspace.Workspace{
				{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", LockOverride: handofffix.Released()},
				{ID: "w2", RepositoryID: "r1", CheckoutPath: "/wt/b", LockOverride: handofffix.LockHeld(), Status: workspace.StatusLocked},
			},
			want: map[string]string{
				"locks/repo:/repo/wt:/wt/a": `{"lockOverride":false}`,
				"locks/repo:/repo/wt:/wt/b": `{"lockOverride":true}`,
			},
			counts: migratetally.Counts{"lock-overrides": 2},
		},
		"only non-default merge strategies are carried": {
			workspaces: []workspace.Workspace{
				{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", MergeStrategy: "squash"},
				{ID: "w2", RepositoryID: "r1", CheckoutPath: "/wt/b", MergeStrategy: workspace.MergeStrategyMerge},
				{ID: "w3", RepositoryID: "r1", CheckoutPath: "/wt/c"},
			},
			want:   map[string]string{"locks/repo:/repo/wt:/wt/a": `{"mergeStrategy":"squash"}`},
			counts: migratetally.Counts{"merge-strategies": 1},
		},
		"a lock and a strategy share one record": {
			workspaces: []workspace.Workspace{
				{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", Status: workspace.StatusLocked, MergeStrategy: "rebase"},
			},
			want:   map[string]string{"locks/repo:/repo/wt:/wt/a": `{"lockOverride":true,"mergeStrategy":"rebase"}`},
			counts: migratetally.Counts{"lock-overrides": 1, "merge-strategies": 1},
		},
		"a workspace with nothing to carry hands nothing": {
			workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", Status: "new"}},
			want:       map[string]string{},
			counts:     migratetally.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := handofffix.RunHandoff(t, handofffix.HandoffCase{Workspaces: tc.workspaces})

			handofffix.RequireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
