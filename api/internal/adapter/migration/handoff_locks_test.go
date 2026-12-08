package migration_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	gitdomain "github.com/char2cs/crowbar/api/internal/domain/git"
)

func TestHandoffImpl_CarriesLocksAndStrategies(t *testing.T) {
	tests := map[string]struct {
		workspaces []domain.Workspace
		want       map[string]string
		counts     migrate.Counts
	}{
		"import-locked branch without override keeps its lock": {
			workspaces: []domain.Workspace{{ID: "w1", RepoID: "r1", Branch: "feat", WorktreePath: "/wt/feat", Status: domain.WorkspaceStatusLocked}},
			want:       map[string]string{"locks/repo:/repo/wt:/wt/feat": `{"lockOverride":true}`},
			counts:     migrate.Counts{"lock-overrides": 1},
		},
		"explicit overrides are carried either way": {
			workspaces: []domain.Workspace{
				{ID: "w1", RepoID: "r1", WorktreePath: "/wt/a", LockOverride: released()},
				{ID: "w2", RepoID: "r1", WorktreePath: "/wt/b", LockOverride: held(), Status: domain.WorkspaceStatusLocked},
			},
			want: map[string]string{
				"locks/repo:/repo/wt:/wt/a": `{"lockOverride":false}`,
				"locks/repo:/repo/wt:/wt/b": `{"lockOverride":true}`,
			},
			counts: migrate.Counts{"lock-overrides": 2},
		},
		"only non-default merge strategies are carried": {
			workspaces: []domain.Workspace{
				{ID: "w1", RepoID: "r1", WorktreePath: "/wt/a", MergeStrategy: gitdomain.MergeStrategySquash},
				{ID: "w2", RepoID: "r1", WorktreePath: "/wt/b", MergeStrategy: gitdomain.MergeStrategyMerge},
				{ID: "w3", RepoID: "r1", WorktreePath: "/wt/c"},
			},
			want:   map[string]string{"locks/repo:/repo/wt:/wt/a": `{"mergeStrategy":"squash"}`},
			counts: migrate.Counts{"merge-strategies": 1},
		},
		"a lock and a strategy share one record": {
			workspaces: []domain.Workspace{
				{ID: "w1", RepoID: "r1", WorktreePath: "/wt/a", Status: domain.WorkspaceStatusLocked, MergeStrategy: gitdomain.MergeStrategyRebase},
			},
			want:   map[string]string{"locks/repo:/repo/wt:/wt/a": `{"lockOverride":true,"mergeStrategy":"rebase"}`},
			counts: migrate.Counts{"lock-overrides": 1, "merge-strategies": 1},
		},
		"a workspace with nothing to carry hands nothing": {
			workspaces: []domain.Workspace{{ID: "w1", RepoID: "r1", WorktreePath: "/wt/a", Status: domain.WorkspaceStatusNew}},
			want:       map[string]string{},
			counts:     migrate.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := runHandoff(t, handoffCase{workspaces: tc.workspaces})

			requireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
