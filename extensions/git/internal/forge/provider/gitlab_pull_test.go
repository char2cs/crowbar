package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

func TestGitLabStatesMapToThreeStatuses(t *testing.T) {
	cases := []struct {
		state string
		want  string
	}{
		{"opened", "open"},
		{"OPENED", "open"},
		{"merged", "merged"},
		{"closed", "closed"},
		{"locked", "closed"},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			r := double.NewRig()
			r.GitlabSignedIn()
			r.Exec.Ok(double.GlabOpen, `[{"iid":1,"state":"`+tc.state+`"}]`)
			expect.Equal(t, r.Forge.OpenPullRequests(double.Repo), []pull.PRLink{{Number: 1, Status: tc.want}})
		})
	}
}

func TestGitLabMergeRequestsNeedNoSlug(t *testing.T) {
	r := double.NewRig()
	r.Exec.Ok(double.RemoteCall, "https://gitlab.com")
	r.Exec.Ok(double.GlabAuth, "")
	r.Exec.Ok(double.GlabBranch, "trunk")
	expect.Equal(t, r.Forge.ProtectedBranches(double.Repo), []string{"trunk"})
}
