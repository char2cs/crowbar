package handoffrecord_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestHandoffImpl_KeysRecordsByOwnerKey(t *testing.T) {
	locked := workspace.StatusLocked
	tests := map[string]struct {
		workspaces []workspace.Workspace
		want       map[string]string
		counts     migrate.Counts
	}{
		"a worktree is keyed by its path": {
			workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/wt:/wt/a": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"a placeholder with no path is keyed by branch": {
			workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", RefName: "held", Provisioning: workspace.Placeholder, Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:held": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"a workspace with no path is keyed by branch": {
			workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", RefName: "fallback", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:fallback": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"the main checkout is the repo folder": {
			workspaces: []workspace.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/repo", Status: locked}},
			want:       map[string]string{"locks/repo:/repo": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"home, deleted and repo-less workspaces hand nothing": {
			workspaces: []workspace.Workspace{
				{ID: "w1", RepositoryID: "r1", Kind: workspace.KindHome, Status: locked},
				{ID: "w2", RepositoryID: "r1", CheckoutPath: "/wt/d", Status: workspace.StatusDeleted, LockOverride: handofffix.LockHeld()},
				{ID: "w3", RepositoryID: "gone", CheckoutPath: "/wt/e", LockOverride: handofffix.LockHeld()},
			},
			want:   map[string]string{},
			counts: migrate.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := handofffix.RunHandoff(t, handofffix.HandoffCase{Workspaces: tc.workspaces})

			handofffix.RequireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
