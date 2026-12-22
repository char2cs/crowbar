package forge_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
)

func TestProtectedBranches(t *testing.T) {
	defaults := []string{"main", "develop", "master"}
	cases := []struct {
		name  string
		setup func(r *double.Rig)
		want  []string
	}{
		{"github list", func(r *double.Rig) { r.GithubSignedIn(); r.Exec.Ok(double.GhBranches, "main\n\n  release \n") }, []string{"main", "release"}},
		{"gitlab list", func(r *double.Rig) { r.GitlabSignedIn(); r.Exec.Ok(double.GlabBranch, "trunk\n") }, []string{"trunk"}},
		{"empty list is not a fallback", func(r *double.Rig) { r.GithubSignedIn(); r.Exec.Ok(double.GhBranches, "") }, nil},
		{"lookup failure", func(r *double.Rig) { r.GithubSignedIn(); r.Exec.Exit(double.GhBranches, "boom") }, defaults},
		{"no forge", func(r *double.Rig) { r.Exec.Exit(double.RemoteCall, "") }, defaults},
		{"signed out", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Exit(double.GhAuthCall, "")
		}, defaults},
		{"unparsable remote", func(r *double.Rig) { r.Exec.Ok(double.RemoteCall, "github.com"); r.Exec.Ok(double.GhAuthCall, "") }, defaults},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			tc.setup(r)
			expect.Equal(t, r.Forge.ProtectedBranches(double.Repo), tc.want)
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
			r := double.NewRig()
			r.GithubSignedIn()
			r.Exec.Ok(double.GhBranches, "main")
			r.Forge.ProtectedBranches(double.Repo)
			r.Clock.Advance(tc.elapsed)
			r.Forge.ProtectedBranches(double.Repo)
			expect.Equal(t, r.Exec.Count(double.GhBranches), tc.wantReads)
		})
	}
}

func TestProtectedFailuresAreNotCached(t *testing.T) {
	r := double.NewRig()
	r.GithubSignedIn()
	r.Exec.Exit(double.GhBranches, "boom")
	r.Forge.ProtectedBranches(double.Repo)
	r.Exec.Ok(double.GhBranches, "main")
	expect.Equal(t, r.Forge.ProtectedBranches(double.Repo), []string{"main"})
}

func TestProtectedCacheIsSharedByRemote(t *testing.T) {
	r := double.NewRig()
	r.GithubSignedIn()
	r.Exec.Ok(double.GhBranches, "main")
	r.Forge.ProtectedBranches("/repo/one")
	r.Forge.ProtectedBranches("/repo/two")
	expect.Equal(t, r.Exec.Count(double.GhBranches), 1)
}

func TestPollOnViewWithoutAForgeProtectsTheDefaultBranches(t *testing.T) {
	disabled := []struct {
		name  string
		setup func(r *double.Rig)
	}{
		{"no remote", func(r *double.Rig) { r.Exec.Exit(double.RemoteCall, "") }},
		{"unknown remote", func(r *double.Rig) { r.Exec.Ok(double.RemoteCall, "https://bitbucket.org/a/b") }},
		{"signed out", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Exit(double.GhAuthCall, "")
		}},
	}
	branches := []struct {
		name      string
		protected bool
	}{{"main", true}, {"develop", true}, {"master", true}, {"feature", false}}
	for _, forge := range disabled {
		for _, branch := range branches {
			t.Run(forge.name+" "+branch.name, func(t *testing.T) {
				r := double.NewRig()
				forge.setup(r)
				state, err := r.Forge.PollOnView(double.Repo, branch.name)
				expect.Equal(t, err, nil)
				expect.Equal(t, state, pull.State{Protected: branch.protected})
			})
		}
	}
}
