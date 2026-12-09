package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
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
			r := newRig()
			r.githubSignedIn()
			r.exec.ok(ghOpenList, `[{"number":1,"state":"`+tc.state+`"}]`)
			requireEqual(t, r.forge.OpenPullRequests(repo), []forge.PRLink{{Number: 1, Status: tc.want}})
		})
	}
}
