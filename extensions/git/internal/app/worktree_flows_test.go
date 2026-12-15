package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestBranchOutQueuesTheMoveOfTheThreadIntoANewWorktree(t *testing.T) {
	w := newTestWorld(t)
	turn := fake.TurnInfo{ID: "turn-1"}
	w.host.Threads.Seed(fake.ThreadInfo{ID: "t1", SpaceID: testSpace, State: "idle", LastTurn: &turn}, "")
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), ThreadID: "t1", CWD: w.repo.Dir()}
	if _, err := w.router.Tool("branch_out", call, `{"name":"feat-x"}`); err != nil {
		t.Fatalf("branch_out: %v", err)
	}
	moves := w.host.Threads.Moves()
	if len(moves) != 1 || moves[0].Prepare == nil || *moves[0].Prepare != "git.branch-out-cut" {
		t.Fatalf("moves = %+v", moves)
	}
}

func TestNewThreadFooterOffersTheBranchChoiceOnARepository(t *testing.T) {
	cases := []struct {
		name      string
		key       func(w *testWorld) string
		wantItems int
	}{
		{"a repository", func(w *testWorld) string { return w.repoKey() }, 1},
		{"a folder git does not own", func(*testWorld) string { return "user:folder" }, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newTestWorld(t)
			items := w.router.Slot("new-thread.footer", []guest.Call{{SpaceID: testSpace, FolderKey: tc.key(w), CWD: w.repo.Dir()}})
			if len(items) != 1 || len(items[0]) != tc.wantItems {
				t.Fatalf("items = %+v, want %d", items, tc.wantItems)
			}
		})
	}
}
