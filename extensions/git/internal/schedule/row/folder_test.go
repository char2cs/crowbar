package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

func TestOnlyAPlacedWorktreeOnABranchIsPollable(t *testing.T) {
	placed := row.Folder{Kind: row.KindWorktree, Path: "/w", Branch: "feat"}
	if !placed.Pollable() {
		t.Fatal("a placed worktree is not pollable")
	}
	repository, detached, unplaced := placed, placed, placed
	repository.Kind, detached.Branch, unplaced.Path = row.KindRepo, "", ""
	for _, folder := range []row.Folder{repository, detached, unplaced} {
		if folder.Pollable() {
			t.Fatalf("%+v is pollable", folder)
		}
	}
}
