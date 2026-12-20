package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

func TestGitHubStatesMapToThreeStatuses(t *testing.T) {
	cases := []struct {
		state string
		want  string
	}{
		{"OPEN", "open"},
		{"open", "open"},
		{"MERGED", "merged"},
		{"CLOSED", "closed"},
		{"", "closed"},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			r := double.NewRig()
			r.GithubSignedIn()
			r.Exec.Ok(double.GhOpenList, `[{"number":1,"state":"`+tc.state+`"}]`)
			expect.Equal(t, r.Forge.OpenPullRequests(double.Repo), []pull.PRLink{{Number: 1, Status: tc.want}})
		})
	}
}
