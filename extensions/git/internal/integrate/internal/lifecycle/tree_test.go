package lifecycle_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/parent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

func TestParentFromPRStopsOnParentLoops(t *testing.T) {
	w := fake.NewWorld()
	w.Edit(fake.AKey, func(f *kind.Folder) { f.Parent = fake.BKey })
	err := w.Parenter().ParentFromPR(parent.PRParentRequest{Space: fake.Space, Key: fake.CKey, TargetBranch: "feat/a"})
	if err != nil {
		t.Fatalf("parent from PR: %v", err)
	}
	if want := []string{"wt:c>wt:a"}; !slices.Equal(w.Moves, want) {
		t.Fatalf("moves = %v, want %v", w.Moves, want)
	}
}

func TestMergeRefusesWhenUserFoldersLoop(t *testing.T) {
	w := fake.NewWorld()
	w.Edit(fake.UserKey, func(f *kind.Folder) { f.Parent = "user:v" })
	w.Folders = append(w.Folders, kind.Folder{Key: "user:v", Parent: fake.UserKey, Kind: kind.User})
	_, err := w.Service().Merge(combine.MergeRequest{Space: fake.Space, Key: fake.UnderUser})
	if !fake.RefusedWith(err, "This branch has no parent to merge into.") {
		t.Fatalf("err = %v, want no parent", err)
	}
}

func TestReparentCountsOnlyOwnedChildren(t *testing.T) {
	w := fake.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/uu", "base", "merge-base", "feat/a", "feat/uu")
	w.Script("/w/uu", "base", "merge-base", "tip-a", "feat/uu")
	w.Edit(fake.UserKey, func(f *kind.Folder) { f.Parent = fake.RepoKey })
	w.Edit(fake.BKey, func(f *kind.Folder) { f.Parent = fake.CKey })
	_, err := w.Service().Reparent(reparent.Request{Space: fake.Space, Key: fake.UnderUser, ToOwnedKey: fake.AKey})
	if err != nil {
		t.Fatalf("reparent: %v", err)
	}
	if want := []string{"wt:uu>wt:a"}; !slices.Equal(w.Moves, want) {
		t.Fatalf("moves = %v, want %v", w.Moves, want)
	}
}
