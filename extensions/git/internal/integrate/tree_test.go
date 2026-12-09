package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

func TestParentFromPRStopsOnParentLoops(t *testing.T) {
	w := newWorld()
	w.edit(aKey, func(f *integrate.Folder) { f.Parent = bKey })
	err := w.service().ParentFromPR(integrate.PRParentRequest{Space: space, Key: cKey, TargetBranch: "feat/a"})
	if err != nil {
		t.Fatalf("parent from PR: %v", err)
	}
	if want := []string{"wt:c>wt:a"}; !slices.Equal(w.moves, want) {
		t.Fatalf("moves = %v, want %v", w.moves, want)
	}
}

func TestMergeRefusesWhenUserFoldersLoop(t *testing.T) {
	w := newWorld()
	w.edit(userKey, func(f *integrate.Folder) { f.Parent = "user:v" })
	w.folders = append(w.folders, integrate.Folder{Key: "user:v", Parent: userKey, Kind: integrate.KindUser})
	_, err := w.service().Merge(integrate.MergeRequest{Space: space, Key: underUser})
	if !refusedWith(err, "This branch has no parent to merge into.") {
		t.Fatalf("err = %v, want no parent", err)
	}
}

func TestReparentCountsOnlyOwnedChildren(t *testing.T) {
	w := newWorld()
	w.script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.script("/w/uu", "base", "merge-base", "feat/a", "feat/uu")
	w.script("/w/uu", "base", "merge-base", "tip-a", "feat/uu")
	w.edit(userKey, func(f *integrate.Folder) { f.Parent = repoKey })
	w.edit(bKey, func(f *integrate.Folder) { f.Parent = cKey })
	_, err := w.service().Reparent(integrate.ReparentRequest{Space: space, Key: underUser, ToOwnedKey: aKey})
	if err != nil {
		t.Fatalf("reparent: %v", err)
	}
	if want := []string{"wt:uu>wt:a"}; !slices.Equal(w.moves, want) {
		t.Fatalf("moves = %v, want %v", w.moves, want)
	}
}
