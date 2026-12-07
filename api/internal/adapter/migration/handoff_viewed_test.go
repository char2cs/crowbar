package migration_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestHandoffImpl_CarriesViewedMarksOfLocalWorkspaces(t *testing.T) {
	local := []domain.Workspace{{ID: "w1", RepoID: "r1", WorktreePath: "/wt/a"}}
	tests := map[string]struct {
		viewed string
		want   map[string]string
		counts migrate.Counts
	}{
		"marks of a remote host's workspace are dropped": {
			viewed: `{"w1":{"a.go":"sig1","b.go":"sig2"},"remote-ws":{"c.go":"sig3"}}`,
			want:   map[string]string{"review/repo:/repo/wt:/wt/a": `{"a.go":"sig1","b.go":"sig2"}`},
			counts: migrate.Counts{"viewed-marks": 2},
		},
		"a workspace with no marks hands nothing": {
			viewed: `{"w1":{}}`,
			want:   map[string]string{},
			counts: migrate.Counts{},
		},
		"unreadable marks are left behind": {
			viewed: `{not json`,
			want:   map[string]string{},
			counts: migrate.Counts{},
		},
		"no file hands nothing": {
			want:   map[string]string{},
			counts: migrate.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := runHandoff(t, handoffCase{workspaces: local, viewed: tc.viewed})

			requireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
