package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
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
			r := newRig()
			r.gitlabSignedIn()
			r.exec.ok(glabOpen, `[{"iid":1,"state":"`+tc.state+`"}]`)
			requireEqual(t, r.forge.OpenPullRequests(repo), []forge.PRLink{{Number: 1, Status: tc.want}})
		})
	}
}

func TestGitLabMergeRequestsNeedNoSlug(t *testing.T) {
	r := newRig()
	r.exec.ok(remoteCall, "https://gitlab.com")
	r.exec.ok(glabAuth, "")
	r.exec.ok(glabBranch, "trunk")
	requireEqual(t, r.forge.ProtectedBranches(repo), []string{"trunk"})
}
