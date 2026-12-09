package forge_test

import (
	"testing"
	"time"
)

func TestProtectedBranches(t *testing.T) {
	defaults := []string{"main", "develop", "master"}
	cases := []struct {
		name  string
		setup func(r *rig)
		want  []string
	}{
		{"github list", func(r *rig) { r.githubSignedIn(); r.exec.ok(ghBranches, "main\n\n  release \n") }, []string{"main", "release"}},
		{"gitlab list", func(r *rig) { r.gitlabSignedIn(); r.exec.ok(glabBranch, "trunk\n") }, []string{"trunk"}},
		{"empty list is not a fallback", func(r *rig) { r.githubSignedIn(); r.exec.ok(ghBranches, "") }, nil},
		{"lookup failure", func(r *rig) { r.githubSignedIn(); r.exec.exit(ghBranches, "boom") }, defaults},
		{"no forge", func(r *rig) { r.exec.exit(remoteCall, "") }, defaults},
		{"signed out", func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") }, defaults},
		{"unparsable remote", func(r *rig) { r.exec.ok(remoteCall, "github.com"); r.exec.ok(ghAuthCall, "") }, defaults},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			requireEqual(t, r.forge.ProtectedBranches(repo), tc.want)
		})
	}
}

func TestProtectedBranchesAreCachedForFiveMinutes(t *testing.T) {
	cases := []struct {
		name      string
		elapsed   time.Duration
		wantReads int
	}{
		{"within the window", 5*time.Minute - time.Second, 1},
		{"after the window", 5 * time.Minute, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.githubSignedIn()
			r.exec.ok(ghBranches, "main")
			r.forge.ProtectedBranches(repo)
			r.clock.advance(tc.elapsed)
			r.forge.ProtectedBranches(repo)
			requireEqual(t, r.exec.count(ghBranches), tc.wantReads)
		})
	}
}

func TestProtectedFailuresAreNotCached(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.exit(ghBranches, "boom")
	r.forge.ProtectedBranches(repo)
	r.exec.ok(ghBranches, "main")
	requireEqual(t, r.forge.ProtectedBranches(repo), []string{"main"})
}

func TestProtectedCacheIsSharedByRemote(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.ok(ghBranches, "main")
	r.forge.ProtectedBranches("/repo/one")
	r.forge.ProtectedBranches("/repo/two")
	requireEqual(t, r.exec.count(ghBranches), 1)
}
