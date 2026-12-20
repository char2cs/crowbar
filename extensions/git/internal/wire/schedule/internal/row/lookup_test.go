package row_test

import (
	"testing"

	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type lookupCase struct {
	name string
	key  string
	path string
	want string
}

func (tc lookupCase) run(r *rig) func(t *testing.T) {
	return func(t *testing.T) {
		r.seed(tc.key, "", tc.path, "")
		listed, err := r.deps().Folders.List(spaceID)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		requireEqual(t, branchOf(listed, tc.key), tc.want)
	}
}

func TestLookupFindsTheBranchOfACheckoutByPath(t *testing.T) {
	r := newRig(t)
	_, path := r.addBranch(featBranch, r.repoKey())
	cases := []lookupCase{
		{"repo root", r.repoKey(), r.repo.Dir(), mainBranch},
		{"worktree", owner.WorktreeKey(r.repo.Dir(), path), path, featBranch},
		{"placeholder", owner.BranchKey(r.repo.Dir(), "held"), "", "held"},
		{"no path", owner.WorktreeKey(r.repo.Dir(), "/unplaced"), "", ""},
		{"unknown checkout", owner.WorktreeKey(r.repo.Dir(), "/elsewhere"), "/elsewhere", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(r))
	}
}

func TestLookupFailsWhenTheWorktreesCannotBeListed(t *testing.T) {
	r := newRig(t)
	r.seed(owner.WorktreeKey("/missing", "/w"), "", "/w", "")
	if _, err := r.deps().Folders.List(spaceID); err == nil {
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
