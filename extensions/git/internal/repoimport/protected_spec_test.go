package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const placeholderKey = repoKey + "/branch:develop"

type heldCase struct {
	name   string
	holder worktree.Holder
	state  record.State
}

func (c heldCase) run(t *testing.T) {
	w := newWorld()
	w.protected = []string{"develop"}
	w.local["develop"] = true
	w.holders["develop"] = c.holder
	w.repo(t, "")
	stored := w.get(placeholderKey)
	spec := stored.Spec
	if spec.State != c.state || spec.Path != nil {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.Style.Font != record.FontMono || *spec.Parent != repoKey {
		t.Fatalf("spec = %+v", spec)
	}
	want := lock.Folder{ID: stored.ID, Owner: placeholderKey, Kind: lock.KindPlaceholder}
	if len(w.locks) != 1 || w.locks[0] != want {
		t.Fatalf("locks = %v, want %v", w.locks, want)
	}
	if len(w.checkedOut) != 0 {
		t.Fatalf("checked out = %v", w.checkedOut)
	}
}

func TestHeldBranchesBecomePlaceholders(t *testing.T) {
	ready := record.State{Phase: record.PhaseReady}
	tests := []heldCase{
		{
			name:   "held by the main checkout",
			holder: worktree.Holder{Kind: worktree.HeldByHome, Path: repoPath},
			state:  ready,
		},
		{
			name:   "held inside the space",
			holder: worktree.Holder{Kind: worktree.HeldByExternal, Path: "/work/other"},
			state:  ready,
		},
		{
			name:   "held outside the space",
			holder: worktree.Holder{Kind: worktree.HeldByExternal, Path: "/home/u/other"},
			state:  record.State{Phase: record.PhaseFailed, Detail: "held outside this Space"},
		},
		{
			name:   "held by another Crowbar worktree",
			holder: worktree.Holder{Kind: worktree.HeldByManaged, Path: "/home/u/.crowbar/x"},
			state: record.State{
				Phase:  record.PhaseFailed,
				Detail: "branch is checked out in another Crowbar workspace",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
