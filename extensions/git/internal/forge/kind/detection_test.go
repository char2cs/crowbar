package kind_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

func TestDetectionIsCachedPerPath(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(r *double.Rig)
		elapsed   time.Duration
		wantProbe int
	}{
		{"enabled stays for five minutes", func(r *double.Rig) { r.GithubSignedIn() }, 5*time.Minute - time.Second, 1},
		{"enabled expires after five minutes", func(r *double.Rig) { r.GithubSignedIn() }, 5 * time.Minute, 2},
		{"miss stays for a minute", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Exit(double.GhAuthCall, "")
		}, time.Minute - time.Second, 1},
		{"miss expires after a minute", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Exit(double.GhAuthCall, "")
		}, time.Minute, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			r.Forge.Capability(double.Repo)
			r.Clock.Advance(tc.elapsed)
			r.Forge.Capability(double.Repo)
			expect.Equal(t, r.Exec.Count(double.RemoteCall), tc.wantProbe)
		})
	}
}
