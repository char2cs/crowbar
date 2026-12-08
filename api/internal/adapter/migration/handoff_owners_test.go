package migration_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestHandoffImpl_KeysRecordsByOwnerKey(t *testing.T) {
	locked := domain.WorkspaceStatusLocked
	tests := map[string]struct {
		workspaces []domain.Workspace
		want       map[string]string
		counts     migrate.Counts
	}{
		"a worktree is keyed by its path": {
			workspaces: []domain.Workspace{{ID: "w1", RepoID: "r1", WorktreePath: "/wt/a", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/wt:/wt/a": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"a placeholder with no path is keyed by branch": {
			workspaces: []domain.Workspace{{ID: "w1", RepoID: "r1", Branch: "held", Provisioning: domain.WorkspacePlaceholder, Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:held": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"a workspace with no path is keyed by branch": {
			workspaces: []domain.Workspace{{ID: "w1", RepoID: "r1", Branch: "fallback", Status: locked}},
			want:       map[string]string{"locks/repo:/repo/branch:fallback": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"the main checkout is the repo folder": {
			workspaces: []domain.Workspace{{ID: "w1", RepoID: "r1", WorktreePath: "/repo", Status: locked}},
			want:       map[string]string{"locks/repo:/repo": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"home, deleted and repo-less workspaces hand nothing": {
			workspaces: []domain.Workspace{
				{ID: "w1", RepoID: "r1", Kind: domain.WorkspaceKindHome, Status: locked},
				{ID: "w2", RepoID: "r1", WorktreePath: "/wt/d", Status: domain.WorkspaceStatusDeleted, LockOverride: held()},
				{ID: "w3", RepoID: "gone", WorktreePath: "/wt/e", LockOverride: held()},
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
