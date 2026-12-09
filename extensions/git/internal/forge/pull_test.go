package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

func TestPullRequestRanking(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  *forge.PRInfo
	}{
		{
			name: "open beats a newer merged one",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":9,"state":"MERGED","url":"u9","title":"t9","baseRefName":"main"},{"number":3,"state":"OPEN","url":"u3","title":"t3","baseRefName":"dev"}]`)
			},
			want: &forge.PRInfo{Number: 3, Status: "open", URL: "u3", Title: "t3", TargetBranch: "dev"},
		},
		{
			name: "newer open wins over older open",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":3,"state":"OPEN","baseRefName":"a"},{"number":8,"state":"open","baseRefName":"b"},{"number":5,"state":"OPEN","baseRefName":"c"}]`)
			},
			want: &forge.PRInfo{Number: 8, Status: "open", TargetBranch: "b"},
		},
		{
			name: "newer closed wins over older closed",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":8,"state":"CLOSED","baseRefName":"b"},{"number":2,"state":"CLOSED","baseRefName":"a"}]`)
			},
			want: &forge.PRInfo{Number: 8, Status: "closed", TargetBranch: "b"},
		},
		{
			name: "gitlab opened beats merged",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabPRList, `[{"iid":4,"state":"opened","target_branch":"main"},{"iid":6,"state":"merged","target_branch":"main","sha":"deadbeef"}]`)
			},
			want: &forge.PRInfo{Number: 4, Status: "open", TargetBranch: "main"},
		},
		{
			name: "gitlab fields map to the shared info",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabPRList, `[{"iid":1,"state":"locked","web_url":"w","title":"T","target_branch":"main"}]`)
			},
			want: &forge.PRInfo{Number: 1, Status: "closed", URL: "w", Title: "T", TargetBranch: "main"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			state, err := r.forge.PollOnView(repo, "feature")
			requireNoError(t, err)
			requireEqual(t, state.PR, tc.want)
		})
	}
}
