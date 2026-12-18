package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

func TestClientFollowsTheDetectedForge(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(r *rig)
		wantTool string
	}{
		{"github", func(r *rig) { r.githubSignedIn() }, "gh"},
		{"gitlab", func(r *rig) { r.gitlabSignedIn() }, "glab"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			r.forge.ProtectedBranches(repo)
			last := r.exec.calls[len(r.exec.calls)-1]
			requireEqual(t, last.Tool, tc.wantTool)
			requireEqual(t, last.Args[0], "api")
		})
	}
}

func TestNoClientWithoutAForge(t *testing.T) {
	r := newRig()
	r.exec.ok(remoteCall, "https://bitbucket.org/a/b")
	requireEqual(t, r.forge.OpenPullRequests(repo), []pull.PRLink(nil))
	requireEqual(t, len(r.exec.calls), 1)
}
