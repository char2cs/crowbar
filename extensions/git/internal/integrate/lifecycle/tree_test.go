package lifecycle_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/parent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
)

func TestParentFromPRStopsOnParentLoops(t *testing.T) {
	w := rootfix.NewWorld()
	w.Edit(rootfix.AKey, func(f *kind.Folder) { f.Parent = rootfix.BKey })
	err := w.Service().ParentFromPR(parent.PRParentRequest{Space: rootfix.Space, Key: rootfix.CKey, TargetBranch: "feat/a"})
	if err != nil {
		t.Fatalf("parent from PR: %v", err)
	}
	if want := []string{"wt:c>wt:a"}; !slices.Equal(w.Moves, want) {
		t.Fatalf("moves = %v, want %v", w.Moves, want)
	}
}

func TestMergeRefusesWhenUserFoldersLoop(t *testing.T) {
	w := rootfix.NewWorld()
	w.Edit(rootfix.UserKey, func(f *kind.Folder) { f.Parent = "user:v" })
	w.Folders = append(w.Folders, kind.Folder{Key: "user:v", Parent: rootfix.UserKey, Kind: kind.User})
	_, err := w.Service().Merge(combine.MergeRequest{Space: rootfix.Space, Key: rootfix.UnderUser})
	if !rootfix.RefusedWith(err, "This branch has no parent to merge into.") {
		t.Fatalf("err = %v, want no parent", err)
	}
}

func TestReparentCountsOnlyOwnedChildren(t *testing.T) {
	w := rootfix.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/uu", "base", "merge-base", "feat/a", "feat/uu")
	w.Script("/w/uu", "base", "merge-base", "tip-a", "feat/uu")
	w.Edit(rootfix.UserKey, func(f *kind.Folder) { f.Parent = rootfix.RepoKey })
	w.Edit(rootfix.BKey, func(f *kind.Folder) { f.Parent = rootfix.CKey })
	_, err := w.Service().Reparent(reparent.Request{Space: rootfix.Space, Key: rootfix.UnderUser, ToOwnedKey: rootfix.AKey})
	if err != nil {
		t.Fatalf("reparent: %v", err)
	}
	if want := []string{"wt:uu>wt:a"}; !slices.Equal(w.Moves, want) {
		t.Fatalf("moves = %v, want %v", w.Moves, want)
	}
}
