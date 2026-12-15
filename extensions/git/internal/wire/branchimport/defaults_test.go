package branchimport_test

import (
	"testing"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type defaultCase struct {
	name  string
	setup func(r *rig)
	want  string
}

func (c defaultCase) run(t *testing.T) {
	r := newRig(t)
	c.setup(r)
	if got := r.deps.Defaults.DefaultBranch(r.repo.Dir()); got != c.want {
		t.Fatalf("default = %q, want %q", got, c.want)
	}
}

func TestDefaultBranchFollowsTheCandidatesThenHead(t *testing.T) {
	cases := []defaultCase{
		{name: "main", setup: func(*rig) {}, want: "main"},
		{name: "develop when main is gone", setup: developOnly, want: "develop"},
		{name: "the checked out branch", setup: renamedHead, want: "trunk"},
		{name: "main when nothing is known", setup: detachedWithoutMain, want: "main"},
		{name: "origin HEAD beats a local main", setup: originHeadDevelop, want: "develop"},
		{name: "last segment of a slashed HEAD", setup: slashedHead, want: "x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNewDefaultsAnswersLikeTheBranchImportDeps(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "-m", "main", "trunk")
	got := wire.NewDefaults(wiregit.NewGit(execRunner{exec: r.repo.Process()})).DefaultBranch(r.repo.Dir())
	if want := r.deps.Defaults.DefaultBranch(r.repo.Dir()); got != want {
		t.Fatalf("default = %q, want %q", got, want)
	}
}

func developOnly(r *rig) {
	r.repo.Git("branch", "develop")
	r.repo.Git("branch", "-m", "main", "other")
}

func renamedHead(r *rig) {
	r.repo.Git("branch", "-m", "main", "trunk")
}

func detachedWithoutMain(r *rig) {
	r.repo.Git("checkout", "--quiet", "--detach")
	r.repo.Git("branch", "-D", "main")
}

func originHeadDevelop(r *rig) {
	r.repo.Git("branch", "develop")
	r.repo.Git("update-ref", "refs/remotes/origin/develop", "HEAD")
	r.repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/develop")
}

func slashedHead(r *rig) {
	r.repo.Git("branch", "-m", "main", "feature/x")
}
