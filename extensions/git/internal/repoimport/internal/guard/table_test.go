package guard_test

import (
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

const placeholderKey = rig.RepoKey + "/branch:develop"

type heldCase struct {
	name   string
	holder checkout.Holder
	state  record.State
}

func (c heldCase) run(t *testing.T) {
	w := rig.NewWorld()
	w.Protected = []string{"develop"}
	w.Local["develop"] = true
	w.Holders["develop"] = c.holder
	w.Repo(t, "")
	stored := w.Get(placeholderKey)
	spec := stored.Spec
	if spec.State != c.state || spec.Path != nil {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.ForThread == nil {
		t.Fatalf("spec = %+v", spec)
	}
	if spec.Style.Font != record.FontMono || *spec.Parent != rig.RepoKey {
		t.Fatalf("spec = %+v", spec)
	}
	want := site.Folder{ID: stored.ID, Owner: placeholderKey, Kind: scope.KindPlaceholder}
	if len(w.Locks) != 1 || w.Locks[0] != want {
		t.Fatalf("locks = %v, want %v", w.Locks, want)
	}
	if len(w.CheckedOut) != 0 {
		t.Fatalf("checked out = %v", w.CheckedOut)
	}
}

func TestHeldBranchesBecomePlaceholders(t *testing.T) {
	ready := record.State{Phase: record.PhaseReady}
	tests := []heldCase{
		{
			name:   "held by the main checkout",
			holder: checkout.Holder{Kind: checkout.HeldByHome, Path: rig.RepoPath},
			state:  ready,
		},
		{
			name:   "held inside the space",
			holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/other"},
			state:  ready,
		},
		{
			name:   "held outside the space",
			holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/home/u/other"},
			state:  record.State{Phase: record.PhaseFailed, Detail: "held outside this Space"},
		},
		{
			name:   "held by another Crowbar worktree",
			holder: checkout.Holder{Kind: checkout.HeldByManaged, Path: "/home/u/.crowbar/x"},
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
