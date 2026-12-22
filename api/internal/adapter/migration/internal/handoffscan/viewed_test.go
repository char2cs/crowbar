package handoffscan_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handofffix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestHandoffImpl_CarriesViewedMarksOfLocalWorkspaces(t *testing.T) {
	local := []workspace.Workspace{{ID: "w1", RepositoryID: "r1", CheckoutPath: "/wt/a"}}
	tests := map[string]struct {
		viewed string
		want   map[string]string
		counts migratetally.Counts
	}{
		"marks of a remote host's workspace are dropped": {
			viewed: `{"w1":{"a.go":"sig1","b.go":"sig2"},"remote-ws":{"c.go":"sig3"}}`,
			want:   map[string]string{"review/repo:/repo/wt:/wt/a": `{"a.go":"sig1","b.go":"sig2"}`},
			counts: migratetally.Counts{"viewed-marks": 2},
		},
		"a workspace with no marks hands nothing": {
			viewed: `{"w1":{}}`,
			want:   map[string]string{},
			counts: migratetally.Counts{},
		},
		"unreadable marks are left behind": {
			viewed: `{not json`,
			want:   map[string]string{},
			counts: migratetally.Counts{},
		},
		"no file hands nothing": {
			want:   map[string]string{},
			counts: migratetally.Counts{},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			run := handofffix.RunHandoff(t, handofffix.HandoffCase{Workspaces: local, Viewed: tc.viewed})

			handofffix.RequireHandoff(t, run, tc.want, tc.counts)
		})
	}
}
