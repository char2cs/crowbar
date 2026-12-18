package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type footerCase struct {
	name      string
	key       func(w *testWorld) string
	wantItems int
}

func (tc footerCase) run(t *testing.T) {
	w := newTestWorld(t)
	call := invocation.Call{SpaceID: testSpace, FolderKey: tc.key(w), CWD: w.repo.Dir()}
	items := w.router.Slot("new-thread.footer", []invocation.Call{call})
	if len(items) != 1 || len(items[0]) != tc.wantItems {
		t.Fatalf("items = %+v, want %d", items, tc.wantItems)
	}
}

func repositoryKey(w *testWorld) string {
	return w.repoKey()
}

func foreignKey(*testWorld) string {
	return "user:folder"
}

func TestBranchOutQueuesTheMoveOfTheThreadIntoANewWorktree(t *testing.T) {
	w := newTestWorld(t)
	turn := fake.TurnInfo{ID: "turn-1"}
	w.host.Threads.Seed(fake.ThreadInfo{ID: "t1", SpaceID: testSpace, State: "idle", LastTurn: &turn}, "")
	call := invocation.Call{SpaceID: testSpace, FolderKey: w.repoKey(), ThreadID: "t1", CWD: w.repo.Dir()}
	if _, err := w.router.Tool("branch_out", call, `{"name":"feat-x"}`); err != nil {
		t.Fatalf("branch_out: %v", err)
	}
	moves := w.host.Threads.Moves()
	if len(moves) != 1 || moves[0].Prepare == nil {
		t.Fatalf("moves = %+v", moves)
	}
	if *moves[0].Prepare != "git.branch-out-cut" {
		t.Fatalf("prepare = %q", *moves[0].Prepare)
	}
}

func TestNewThreadFooterOffersTheBranchChoiceOnARepository(t *testing.T) {
	cases := []footerCase{
		{"a repository", repositoryKey, 1},
		{"a folder git does not own", foreignKey, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
