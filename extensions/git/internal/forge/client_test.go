package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

func TestClientFollowsTheDetectedForge(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(r *double.Rig)
		wantTool string
	}{
		{"github", func(r *double.Rig) { r.GithubSignedIn() }, "gh"},
		{"gitlab", func(r *double.Rig) { r.GitlabSignedIn() }, "glab"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			r.Forge.ProtectedBranches(double.Repo)
			last := r.Exec.Calls[len(r.Exec.Calls)-1]
			expect.Equal(t, last.Tool, tc.wantTool)
			expect.Equal(t, last.Args[0], "api")
		})
	}
}

func TestNoClientWithoutAForge(t *testing.T) {
	r := double.NewRig()
	r.Exec.Ok(double.RemoteCall, "https://bitbucket.org/a/b")
	expect.Equal(t, r.Forge.OpenPullRequests(double.Repo), []pull.PRLink(nil))
	expect.Equal(t, len(r.Exec.Calls), 1)
}
