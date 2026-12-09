package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

const (
	ancestorCall = "git merge-base --is-ancestor deadbeef feature"
	unrelated    = "git merge-base --is-ancestor cafe feature"
)

func TestPullRequestOwnership(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  *forge.PRInfo
	}{
		{
			name: "merged pull request containing the branch tip is kept",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"MERGED","headRefOid":"deadbeef","baseRefName":"main"}]`)
				r.exec.ok(ancestorCall, "")
			},
			want: &forge.PRInfo{Number: 2, Status: "merged", TargetBranch: "main"},
		},
		{
			name: "closed pull request from an unrelated tip is dropped",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"CLOSED","headRefOid":"cafe"}]`)
				r.exec.exit(unrelated, "")
			},
		},
		{
			name: "merged without a tip is kept",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"MERGED"}]`)
			},
			want: &forge.PRInfo{Number: 2, Status: "merged"},
		},
		{
			name: "open pull request is kept without asking git",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"OPEN","headRefOid":"cafe"}]`)
			},
			want: &forge.PRInfo{Number: 2, Status: "open"},
		},
		{
			name: "no pull requests",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[]`)
			},
		},
		{
			name: "gitlab merge request from an unrelated sha is dropped",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabPRList, `[{"iid":2,"state":"merged","sha":"cafe"}]`)
				r.exec.exit(unrelated, "")
			},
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
