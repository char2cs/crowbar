package branchout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
)

type getCase struct {
	name string
	info thread.ThreadInfo
	want [3]string
}

func (tc getCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		r := newRig(t)
		r.host.Threads.Seed(tc.info, "")
		got, err := r.deps().Threads.Get(tc.info.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		requireEqual(t, [3]string{got.LastTurn, got.PendingMove, got.MoveFailed}, tc.want)
	}
}

func TestThreadViewGetFlattensTheHostThread(t *testing.T) {
	pending, failed := "repo:/r/wt:/w", "boom"
	turn := turn.TurnInfo{ID: turnID}
	cases := []getCase{
		{"bare", thread.ThreadInfo{ID: "a", SpaceID: spaceID}, [3]string{}},
		{"turn", thread.ThreadInfo{ID: "b", SpaceID: spaceID, LastTurn: &turn}, [3]string{turnID, "", ""}},
		{"move and failure", thread.ThreadInfo{ID: "c", SpaceID: spaceID, PendingMove: &pending, MoveFailed: &failed}, [3]string{"", pending, failed}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}

func TestThreadViewGetReportsAMissingThread(t *testing.T) {
	if _, err := newRig(t).deps().Threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}

func TestThreadViewMoveCarriesThePreparedAction(t *testing.T) {
	r := newRig(t)
	if err := r.deps().Threads.Move(threadID, "folder-key", "git.action", cutValues); err != nil {
		t.Fatalf("Move: %v", err)
	}
	moves := r.host.Threads.Moves()
	requireEqual(t, len(moves), 1)
	requireEqual(t, [3]string{moves[0].Folder, *moves[0].Prepare, *moves[0].PrepareValues}, [3]string{"folder-key", "git.action", cutValues})
	if err := r.deps().Threads.Move("none", "folder-key", "a", "{}"); err == nil {
		t.Fatal("Move of a missing thread succeeded")
	}
}
