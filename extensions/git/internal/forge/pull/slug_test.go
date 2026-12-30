package pull_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
)

func TestRemoteFormsResolveTheRepoSlug(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   string
	}{
		{"https with suffix", "https://github.com/acme/app.git", "acme/app"},
		{"https without suffix", "https://github.com/acme/app", "acme/app"},
		{"ssh scp form", "git@github.com:acme/app.git", "acme/app"},
		{"ssh url form", "ssh://git@github.com/acme/app.git", "acme/app"},
		{"nested path", "https://github.com/acme/team/app", "acme/team/app"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			r.Exec.Ok(double.RemoteCall, tc.remote)
			r.Exec.Ok(double.GhAuthCall, "")
			r.Exec.Ok("gh api repos/"+tc.want+"/branches --paginate --jq .[] | select(.protected) | .name", "special")
			expect.Equal(t, r.Forge.ProtectedBranches(double.Repo), []string{"special"})
		})
	}
}

func TestRemoteWithoutPathHasNoSlug(t *testing.T) {
	cases := []string{"https://github.com", "github.com/acme/app", "git@github.com"}
	for _, remote := range cases {
		t.Run(remote, func(t *testing.T) {
			r := double.NewRig()
			r.Exec.Ok(double.RemoteCall, remote)
			r.Exec.Ok(double.GhAuthCall, "")
			expect.Equal(t, r.Forge.OwnerAvatarURL(double.Repo), "")
			expect.Equal(t, r.Exec.Count(double.GhOwnerCall), 0)
		})
	}
}

type hostCase struct {
	remote string
	want   string
}

func (tc hostCase) run(t *testing.T) {
	expect.Equal(t, pull.HostFromURL(tc.remote), tc.want)
}

func TestHostFromURLIsTheMachineOfTheRemote(t *testing.T) {
	cases := []hostCase{
		{"git@github.com:acme/api.git", "github.com"},
		{"https://user@gitlab.example:8443/a/b.git", "gitlab.example"},
		{"ssh://git@gitlab.com:22/a/b", "gitlab.com"},
		{"git@gitlab.com-work:a/b", "gitlab.com"},
		{"/srv/a.git", ""},
	}
	for _, tc := range cases {
		t.Run(tc.remote, tc.run)
	}
}
