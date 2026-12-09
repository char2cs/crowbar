package forge_test

import (
	"testing"
	"time"
)

func TestDetectionIsCachedPerPath(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(r *rig)
		elapsed   time.Duration
		wantProbe int
	}{
		{"enabled stays for five minutes", func(r *rig) { r.githubSignedIn() }, 5*time.Minute - time.Second, 1},
		{"enabled expires after five minutes", func(r *rig) { r.githubSignedIn() }, 5 * time.Minute, 2},
		{"miss stays for a minute", func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") }, time.Minute - time.Second, 1},
		{"miss expires after a minute", func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") }, time.Minute, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			r.forge.Capability(repo)
			r.clock.advance(tc.elapsed)
			r.forge.Capability(repo)
			requireEqual(t, r.exec.count(remoteCall), tc.wantProbe)
		})
	}
}
