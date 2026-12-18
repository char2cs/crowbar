package kind_test

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
)

func TestCapability(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *double.Rig)
		want  kind.Capability
	}{
		{"github signed in", func(r *double.Rig) { r.GithubSignedIn() }, kind.Capability{Kind: kind.KindGitHub, Enabled: true}},
		{"gitlab signed in", func(r *double.Rig) { r.GitlabSignedIn() }, kind.Capability{Kind: kind.KindGitLab, Enabled: true}},
		{"github signed out", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Exit(double.GhAuthCall, "not logged in")
		}, kind.Capability{Kind: kind.KindGitHub}},
		{"gh missing", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Missing(double.GhAuthCall)
		}, kind.Capability{Kind: kind.KindGitHub}},
		{"unknown host", func(r *double.Rig) { r.Exec.Ok(double.RemoteCall, "https://bitbucket.org/a/b") }, kind.Capability{Kind: kind.KindNone}},
		{"no origin", func(r *double.Rig) { r.Exec.Exit(double.RemoteCall, "no such remote") }, kind.Capability{Kind: kind.KindNone}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			expect.Equal(t, r.Forge.Capability(double.Repo), tc.want)
		})
	}
}

func TestKindDecidesWhichCLIChecksSignIn(t *testing.T) {
	cases := []struct {
		name     string
		remote   string
		wantAuth string
	}{
		{"github", double.GithubURL, double.GhAuthCall},
		{"gitlab", double.GitlabURL, double.GlabAuth},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			r.Exec.Ok(double.RemoteCall, tc.remote)
			r.Exec.Ok(tc.wantAuth, "")
			expect.Equal(t, r.Forge.Capability(double.Repo).Enabled, true)
			expect.Equal(t, r.Exec.Count(tc.wantAuth), 1)
		})
	}
}
