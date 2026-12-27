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

type disabledForgeCase struct {
	name  string
	setup func(r *double.Rig)
}

func (tc disabledForgeCase) run(t *testing.T) {
	protected := map[string]bool{"main": true, "develop": true, "master": true, "feature": false}
	for branch, want := range protected {
		r := double.NewRig()
		tc.setup(r)
		state, err := r.Forge.PollOnView(double.Repo, branch)
		expect.Equal(t, err, nil)
		expect.Equal(t, state, pull.State{Protected: want})
	}
}

func TestPollOnViewWithoutAForgeProtectsTheDefaultBranches(t *testing.T) {
	cases := []disabledForgeCase{
		{"no remote", func(r *double.Rig) { r.Exec.Exit(double.RemoteCall, "") }},
		{"unknown remote", func(r *double.Rig) { r.Exec.Ok(double.RemoteCall, "https://bitbucket.org/a/b") }},
		{"signed out", func(r *double.Rig) {
			r.Exec.Ok(double.RemoteCall, double.GithubURL)
			r.Exec.Exit(double.GhAuthCall, "")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type surveyCase struct {
	name    string
	setup   func(r *double.Rig)
	want    pull.Survey
	wantErr bool
}

func (tc surveyCase) run(t *testing.T) {
	r := double.NewRig()
	tc.setup(r)
	got, err := r.Forge.Survey(double.Repo)
	expect.Equal(t, err != nil, tc.wantErr)
	expect.Equal(t, got, tc.want)
}

func signedIn(
	branches func(r *double.Rig),
	pulls func(r *double.Rig),
) func(r *double.Rig) {
	return func(r *double.Rig) {
		r.GithubSignedIn()
		branches(r)
		pulls(r)
	}
}

func TestASurveyAnswersOnlyWhenTheForgeListedEverything(t *testing.T) {
	listed := `[{"number":2,"state":"OPEN","url":"u2","title":"Two","headRefName":"feat","baseRefName":"main"}]`
	open := []pull.PRLink{{Number: 2, Status: "open", URL: "u2", Title: "Two", Head: "feat", Base: "main"}}
	protected := func(r *double.Rig) { r.Exec.Ok(double.GhBranches, "main\n") }
	listing := func(r *double.Rig) { r.Exec.Ok(double.GhOpenList, listed) }
	cases := []surveyCase{
		{name: "both answer", setup: signedIn(protected, listing), want: pull.Survey{Protected: []string{"main"}, Open: open, Answered: true}},
		{name: "no forge", setup: func(r *double.Rig) { r.Exec.Exit(double.RemoteCall, "") }, want: pull.Survey{Protected: []string{"main", "develop", "master"}}},
		{name: "protection fails", setup: signedIn(func(r *double.Rig) { r.Exec.Exit(double.GhBranches, "boom") }, listing), wantErr: true},
		{name: "listing fails", setup: signedIn(protected, func(r *double.Rig) { r.Exec.Exit(double.GhOpenList, "boom") }), wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
