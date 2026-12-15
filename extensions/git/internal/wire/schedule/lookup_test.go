package schedule_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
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
	_, path := r.branch(featBranch, r.repoKey())
	cases := []lookupCase{
		{"repo root", r.repoKey(), r.repo.Dir(), mainBranch},
		{"worktree", folder.WorktreeKey(r.repo.Dir(), path), path, featBranch},
		{"placeholder", folder.BranchKey(r.repo.Dir(), "held"), "", "held"},
		{"no path", folder.WorktreeKey(r.repo.Dir(), "/unplaced"), "", ""},
		{"unknown checkout", folder.WorktreeKey(r.repo.Dir(), "/elsewhere"), "/elsewhere", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(r))
	}
}

func TestLookupFailsWhenTheWorktreesCannotBeListed(t *testing.T) {
	r := newRig(t)
	r.seed(folder.WorktreeKey("/missing", "/w"), "", "/w", "")
	if _, err := r.deps().Folders.List(spaceID); err == nil {
		t.Fatal("List ignored a worktree listing failure")
	}
}
