package pull_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

func TestOpenPullRequests(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *double.Rig)
		want  []pull.PRLink
	}{
		{
			name: "github",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhOpenList, `[{"number":2,"state":"OPEN","url":"u2","title":"Two","headRefName":"b","baseRefName":"a"}]`)
			},
			want: []pull.PRLink{{Head: "b", Base: "a", Number: 2, Status: "open", URL: "u2", Title: "Two"}},
		},
		{
			name: "gitlab",
			setup: func(r *double.Rig) {
				r.GitlabSignedIn()
				r.Exec.Ok(double.GlabOpen, `[{"iid":7,"state":"opened","web_url":"u7","title":"Seven","source_branch":"x","target_branch":"y"}]`)
			},
			want: []pull.PRLink{{Head: "x", Base: "y", Number: 7, Status: "open", URL: "u7", Title: "Seven"}},
		},
		{
			name:  "cli failure",
			setup: func(r *double.Rig) { r.GithubSignedIn(); r.Exec.Exit(double.GhOpenList, "boom") },
		},
		{
			name:  "invalid json",
			setup: func(r *double.Rig) { r.GitlabSignedIn(); r.Exec.Ok(double.GlabOpen, "not json") },
		},
		{
			name:  "signed out",
			setup: func(r *double.Rig) { r.Exec.Ok(double.RemoteCall, double.GitlabURL); r.Exec.Exit(double.GlabAuth, "") },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			expect.Equal(t, r.Forge.OpenPullRequests(double.Repo), tc.want)
		})
	}
}

func TestPullRequestRanking(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *double.Rig)
		want  *pull.PRInfo
	}{
		{
			name: "open beats a newer merged one",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[{"number":9,"state":"MERGED","url":"u9","title":"t9","baseRefName":"main"},{"number":3,"state":"OPEN","url":"u3","title":"t3","baseRefName":"dev"}]`)
			},
			want: &pull.PRInfo{Number: 3, Status: "open", URL: "u3", Title: "t3", TargetBranch: "dev"},
		},
		{
			name: "newer open wins over older open",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[{"number":3,"state":"OPEN","baseRefName":"a"},{"number":8,"state":"open","baseRefName":"b"},{"number":5,"state":"OPEN","baseRefName":"c"}]`)
			},
			want: &pull.PRInfo{Number: 8, Status: "open", TargetBranch: "b"},
		},
		{
			name: "newer closed wins over older closed",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[{"number":8,"state":"CLOSED","baseRefName":"b"},{"number":2,"state":"CLOSED","baseRefName":"a"}]`)
			},
			want: &pull.PRInfo{Number: 8, Status: "closed", TargetBranch: "b"},
		},
		{
			name: "gitlab opened beats merged",
			setup: func(r *double.Rig) {
				r.GitlabSignedIn()
				r.Exec.Ok(double.GlabPRList, `[{"iid":4,"state":"opened","target_branch":"main"},{"iid":6,"state":"merged","target_branch":"main","sha":"deadbeef"}]`)
			},
			want: &pull.PRInfo{Number: 4, Status: "open", TargetBranch: "main"},
		},
		{
			name: "gitlab fields map to the shared info",
			setup: func(r *double.Rig) {
				r.GitlabSignedIn()
				r.Exec.Ok(double.GlabPRList, `[{"iid":1,"state":"locked","web_url":"w","title":"T","target_branch":"main"}]`)
			},
			want: &pull.PRInfo{Number: 1, Status: "closed", URL: "w", Title: "T", TargetBranch: "main"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			state, err := r.Forge.PollOnView(double.Repo, "feature")
			expect.NoError(t, err)
			expect.Equal(t, state.PR, tc.want)
		})
	}
}

const (
	ancestorCall = "git merge-base --is-ancestor deadbeef feature"
	unrelated    = "git merge-base --is-ancestor cafe feature"
)

func TestPullRequestOwnership(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *double.Rig)
		want  *pull.PRInfo
	}{
		{
			name: "merged pull request containing the branch tip is kept",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[{"number":2,"state":"MERGED","headRefOid":"deadbeef","baseRefName":"main"}]`)
				r.Exec.Ok(ancestorCall, "")
			},
			want: &pull.PRInfo{Number: 2, Status: "merged", TargetBranch: "main"},
		},
		{
			name: "closed pull request from an unrelated tip is dropped",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[{"number":2,"state":"CLOSED","headRefOid":"cafe"}]`)
				r.Exec.Exit(unrelated, "")
			},
		},
		{
			name: "merged without a tip is kept",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[{"number":2,"state":"MERGED"}]`)
			},
			want: &pull.PRInfo{Number: 2, Status: "merged"},
		},
		{
			name: "open pull request is kept without asking git",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[{"number":2,"state":"OPEN","headRefOid":"cafe"}]`)
			},
			want: &pull.PRInfo{Number: 2, Status: "open"},
		},
		{
			name: "no pull requests",
			setup: func(r *double.Rig) {
				r.GithubSignedIn()
				r.Exec.Ok(double.GhPRList, `[]`)
			},
		},
		{
			name: "gitlab merge request from an unrelated sha is dropped",
			setup: func(r *double.Rig) {
				r.GitlabSignedIn()
				r.Exec.Ok(double.GlabPRList, `[{"iid":2,"state":"merged","sha":"cafe"}]`)
				r.Exec.Exit(unrelated, "")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			state, err := r.Forge.PollOnView(double.Repo, "feature")
			expect.NoError(t, err)
			expect.Equal(t, state.PR, tc.want)
		})
	}
}
