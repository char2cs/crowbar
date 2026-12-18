package place_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

type ownerCase struct {
	name  string
	owned string
	set   bool
}

func (tc ownerCase) run(t *testing.T) {
	repo := row.Folder{Key: "repo:/repo", Kind: row.KindRepo}
	other := row.Folder{Key: "elsewhere", Kind: row.Kind("user")}
	w := newWorld(repo, other, worktree("a", "feat-a"))
	w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: tc.owned}
	if err := w.service().ThreadCreated(space, "t1"); err != nil {
		t.Fatalf("created = %v", err)
	}
	if got := len(w.chips.placed) == 1; got != tc.set {
		t.Fatalf("set = %v, want %v (released %v)", got, tc.set, w.chips.released)
	}
	if !tc.set && !slices.Equal(w.chips.released, []string{"t1"}) {
		t.Fatalf("released = %v", w.chips.released)
	}
}

func TestOwnerIsTheNearestRepoOrWorktreeFolderOfTheThread(t *testing.T) {
	cases := []ownerCase{
		{name: "worktree", owned: "a", set: true},
		{name: "repo", owned: "repo:/repo", set: true},
		{name: "another kind", owned: "elsewhere"},
		{name: "unlisted", owned: "gone"},
		{name: "none", owned: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
