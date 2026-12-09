package forge_test

import "testing"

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
			r := newRig()
			r.exec.ok(remoteCall, tc.remote)
			r.exec.ok(ghAuthCall, "")
			r.exec.ok("gh api repos/"+tc.want+"/branches --paginate --jq .[] | select(.protected) | .name", "special")
			requireEqual(t, r.forge.ProtectedBranches(repo), []string{"special"})
		})
	}
}

func TestRemoteWithoutPathHasNoSlug(t *testing.T) {
	cases := []string{"https://github.com", "github.com/acme/app", "git@github.com"}
	for _, remote := range cases {
		t.Run(remote, func(t *testing.T) {
			r := newRig()
			r.exec.ok(remoteCall, remote)
			r.exec.ok(ghAuthCall, "")
			requireEqual(t, r.forge.OwnerAvatarURL(repo), "")
			requireEqual(t, r.exec.count(ghOwnerCall), 0)
		})
	}
}
