package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	wirerow "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

type lookupCase struct {
	name string
	key  string
	path string
	want string
}

func (tc lookupCase) run(r *gitspace.Rig) func(t *testing.T) {
	return func(t *testing.T) {
		r.Seed(tc.key, "", tc.path)
		if got := listedNear(t, r, tc.key)[tc.key].Branch; got != tc.want {
			t.Fatalf("branch = %q, want %q", got, tc.want)
		}
	}
}

func TestLookupFindsTheBranchOfACheckoutByPath(t *testing.T) {
	r := gitspace.New(t)
	_, path := r.AddBranch()
	cases := []lookupCase{
		{"repo root", r.RepoKey(), r.Repo.Dir(), gitspace.Main},
		{"worktree", owner.WorktreeKey(r.Repo.Dir(), path), path, gitspace.Branch},
		{"placeholder", owner.BranchKey(r.Repo.Dir(), "held"), "", "held"},
		{"no path", owner.WorktreeKey(r.Repo.Dir(), "/unplaced"), "", ""},
		{"unknown checkout", owner.WorktreeKey(r.Repo.Dir(), "/elsewhere"), "/elsewhere", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(r))
	}
}

func TestLookupFailsWhenTheWorktreesCannotBeListed(t *testing.T) {
	r := gitspace.New(t)
	key := owner.WorktreeKey("/missing", "/w")
	r.Seed(key, "", "/w")
	if _, err := r.Deps().Folders.Near(planner.Space, key); err == nil {
		t.Fatal("near ignored a worktree listing failure")
	}
}

type vanishedLister struct{}

func (vanishedLister) List(string) (
	entries []checkout.Entry,
	err error,
) {
	return nil, problem.Error{Kind: problem.KindNotFound, Message: "no such file"}
}

func TestLookupOfARepositoryThatIsGoneFindsNoBranch(t *testing.T) {
	lookup := wirerow.Lookup{Lister: vanishedLister{}}
	branch, err := lookup.BranchOf(owner.Owner{Kind: owner.KindWorktree, Root: "/missing"}, "/w", map[string][]checkout.Entry{})
	if err != nil || branch != "" {
		t.Fatalf("branch = %q, err = %v", branch, err)
	}
}
