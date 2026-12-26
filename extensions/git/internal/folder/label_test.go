package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
)

func TestLabelKeepsExistingWhenHeadIsDetached(t *testing.T) {
	w := newWorld()
	w.addRepo()
	stored := w.addWorktree(wtPath, "kept")
	w.worktrees = []repo.Worktree{{Path: wtPath}}
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	if label := w.folders[stored.Spec.Key].Spec.Style.Label; label != "kept" {
		t.Fatalf("label = %q", label)
	}
}

func TestLabelKeepsIconAndSubtext(t *testing.T) {
	w := newWorld()
	w.addRepo()
	stored := w.addWorktree(wtPath, "a")
	text := "sub"
	stored.Spec.Style.Icon = "branch"
	stored.Spec.Style.Subtext = &text
	w.folders[stored.Spec.Key] = stored
	w.locked[stored.Spec.Key] = true
	w.worktrees = []repo.Worktree{{Path: wtPath, Branch: "b"}}
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	got := w.folders[stored.Spec.Key].Spec.Style
	requireText(t, got.Icon, "branch")
	if got.Subtext == nil {
		t.Fatal("subtext dropped")
	}
	requireText(t, *got.Subtext, "sub")
}
