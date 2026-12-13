package migration

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestHandoffImpl_KeysRecordsByOwnerKey(t *testing.T) {
	locked := legacyStatusLocked
	tests := map[string]struct {
		workspaces []legacyWorkspace
		want       map[string]string
		counts     migrate.Counts
	}{
		"a worktree is keyed by its path": {
			workspaces: []legacyWorkspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/wt:/wt/a": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"a placeholder with no path is keyed by branch": {
			workspaces: []legacyWorkspace{{ID: "w1", RepositoryID: "r1", RefName: "held", Provisioning: legacyPlaceholder, Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:held": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"a workspace with no path is keyed by branch": {
			workspaces: []legacyWorkspace{{ID: "w1", RepositoryID: "r1", RefName: "fallback", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:fallback": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"the main checkout is the repo folder": {
			workspaces: []legacyWorkspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/repo", Status: locked}},
			want:       map[string]string{"locks/repo:/repo": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"home, deleted and repo-less workspaces hand nothing": {
			workspaces: []legacyWorkspace{
				{ID: "w1", RepositoryID: "r1", Kind: legacyKindHome, Status: locked},
				{ID: "w2", RepositoryID: "r1", CheckoutPath: "/wt/d", Status: legacyStatusDeleted, LockOverride: lockHeld()},
				{ID: "w3", RepositoryID: "gone", CheckoutPath: "/wt/e", LockOverride: lockHeld()},
			},
			want:   map[string]string{},
			counts: migrate.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := runHandoff(t, handoffCase{workspaces: tc.workspaces})

			requireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
