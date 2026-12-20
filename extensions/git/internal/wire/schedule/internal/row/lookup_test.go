package row_test

import (
	"testing"

	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
)

type lookupCase struct {
	name string
	key  string
	path string
	want string
}

func (tc lookupCase) run(r *rig.Rig) func(t *testing.T) {
	return func(t *testing.T) {
		r.Seed(tc.key, "", tc.path, "")
		listed, err := r.Deps().Folders.List(rig.SpaceID)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		rig.RequireEqual(t, branchOf(listed, tc.key), tc.want)
	}
}

func TestLookupFindsTheBranchOfACheckoutByPath(t *testing.T) {
	r := rig.New(t)
	_, path := r.Branch(rig.FeatBranch, r.RepoKey())
	cases := []lookupCase{
		{"repo root", r.RepoKey(), r.Repo.Dir(), rig.MainBranch},
		{"worktree", owner.WorktreeKey(r.Repo.Dir(), path), path, rig.FeatBranch},
		{"placeholder", owner.BranchKey(r.Repo.Dir(), "held"), "", "held"},
		{"no path", owner.WorktreeKey(r.Repo.Dir(), "/unplaced"), "", ""},
		{"unknown checkout", owner.WorktreeKey(r.Repo.Dir(), "/elsewhere"), "/elsewhere", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(r))
	}
}

func TestLookupFailsWhenTheWorktreesCannotBeListed(t *testing.T) {
	r := rig.New(t)
	r.Seed(owner.WorktreeKey("/missing", "/w"), "", "/w", "")
	if _, err := r.Deps().Folders.List(rig.SpaceID); err == nil {
		t.Fatal("List ignored a worktree listing failure")
	}
}

func branchOf(
	listed []row.Folder,
	key string,
) string {
	for _, entry := range listed {
		if entry.Key == key {
			return entry.Branch
		}
	}
	return "<missing>"
}
