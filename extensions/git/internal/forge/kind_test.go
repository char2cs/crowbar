package forge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

func TestKindOf(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   forge.Kind
	}{
		{"github https", "https://github.com/acme/app.git", forge.KindGitHub},
		{"github ssh", "git@github.com:acme/app.git", forge.KindGitHub},
		{"github uppercase", "https://GitHub.com/acme/app", forge.KindGitHub},
		{"gitlab.com", "https://gitlab.com/acme/app.git", forge.KindGitLab},
		{"self hosted gitlab", "git@gitlab.example.org:acme/app.git", forge.KindGitLab},
		{"other host", "https://bitbucket.org/acme/app.git", forge.KindNone},
		{"empty", "", forge.KindNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, forge.KindOf(tc.remote), tc.want)
		})
	}
}

func TestKindDecidesWhichCLIChecksSignIn(t *testing.T) {
	cases := []struct {
		name     string
		remote   string
		wantAuth string
	}{
		{"github", githubURL, ghAuthCall},
		{"gitlab", gitlabURL, glabAuth},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.exec.ok(remoteCall, tc.remote)
			r.exec.ok(tc.wantAuth, "")
			requireEqual(t, r.forge.Capability(repo).Enabled, true)
			requireEqual(t, r.exec.count(tc.wantAuth), 1)
		})
	}
}
