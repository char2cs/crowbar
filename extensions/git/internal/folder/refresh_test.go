package folder_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestRefreshRepoFansOutToEveryWorktree(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	other := "/home/u/.crowbar/spaces/space-1/git/other.1"
	first := w.addWorktree(wtPath, "feat")
	second := w.addWorktree(other, "side")
	w.worktrees = []folder.Worktree{
		{Path: wtPath, Branch: "feat-renamed"},
		{Path: other, Branch: "side"},
	}
	requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
	want := []string{repo.Spec.Key, first.Spec.Key, second.Spec.Key}
	slices.Sort(want)
	got := slices.Clone(w.refreshed)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("refreshed = %v, want %v", got, want)
	}
	if label := w.folders[first.Spec.Key].Spec.Style.Label; label != "feat-renamed" {
		t.Fatalf("label = %q", label)
	}
}

func TestRefreshWorktreeTouchesOnlyItself(t *testing.T) {
	w := newWorld()
	w.addRepo()
	first := w.addWorktree(wtPath, "feat")
	w.addWorktree("/other", "side")
	w.worktrees = []folder.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.service().Refresh(space, first.Spec.Key))
	if !slices.Equal(w.refreshed, []string{first.Spec.Key}) {
		t.Fatalf("refreshed = %v", w.refreshed)
	}
}

func TestRefreshIgnoresForeignFolders(t *testing.T) {
	w := newWorld()
	w.add("user-folder", folder.Spec{})
	requireNoError(t, w.service().Refresh(space, "user-folder"))
	if len(w.refreshed) != 0 {
		t.Fatalf("refreshed = %v", w.refreshed)
	}
}

func TestRefreshReupsertsLabelAfterBranchSwitch(t *testing.T) {
	w := newWorld()
	w.addRepo()
	stored := w.addWorktree(wtPath, "before")
	w.worktrees = []folder.Worktree{{Path: wtPath, Branch: "after"}}
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	if label := w.folders[stored.Spec.Key].Spec.Style.Label; label != "after" {
		t.Fatalf("label = %q", label)
	}
	before := len(w.upserts)
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	if len(w.upserts) != before {
		t.Fatal("unchanged label was upserted again")
	}
}
