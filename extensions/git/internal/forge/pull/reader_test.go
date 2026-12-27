package pull_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/tests/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

func TestPollOnView(t *testing.T) {
	openPR := `[{"number":4,"state":"OPEN","url":"https://github.com/acme/app/pull/4","title":"Add","baseRefName":"main","headRefOid":"abc"}]`
	cases := []struct {
		name      string
		setup     func(r *double.Rig)
		branch    string
		want      pull.State
		wantErr   bool
		wantDebug int
	}{
		{
			name: "protected branch with pull request",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhBranches, "main\nfeature\n")
				r.Exec.Ok(double.GhPRList, openPR)
			},
			branch: "feature",
			want: pull.State{Protected: true, Answered: true, PR: &pull.PRInfo{
				Number: 4, Status: "open", URL: "https://github.com/acme/app/pull/4", Title: "Add", TargetBranch: "main",
			}},
		},
		{
			name: "pull request lookup failure keeps protection",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhBranches, "feature")
				r.Exec.Exit(double.GhPRList, "boom")
			},
			branch:    "feature",
			want:      pull.State{Protected: true},
			wantDebug: 1,
		},
		{
			name: "protected lookup failure",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Exit(double.GhBranches, "boom")
			},
			branch:  "feature",
			wantErr: true,
		},
		{
			name: "signed out forge reports nothing",
			setup: func(r *double.Rig) {
				r.Exec.Ok(double.RemoteCall, double.GithubURL)
				r.Exec.Exit(double.GhAuthCall, "")
			},
			branch: "feature",
			want:   pull.State{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			got, err := r.Forge.PollOnView(double.Repo, tc.branch)
			expect.Equal(t, err != nil, tc.wantErr)
			expect.Equal(t, got, tc.want)
			expect.Equal(t, len(r.Debug.Messages), tc.wantDebug)
		})
	}
}
