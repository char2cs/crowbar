package thread_test

import (
	"testing"

	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

type getCase struct {
	name string
	info domainthread.ThreadInfo
	want [3]string
}

func (tc getCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		r := rig.New(t)
		r.Host.Threads.Seed(tc.info, "")
		got, err := r.Deps().Threads.Get(tc.info.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		rig.RequireEqual(t, [3]string{got.LastTurn, got.PendingMove, got.MoveFailed}, tc.want)
	}
}

func TestThreadViewGetFlattensTheHostThread(t *testing.T) {
	pending, failed := "repo:/r/wt:/w", "boom"
	turn := domainturn.TurnInfo{ID: rig.TurnID}
	cases := []getCase{
		{"bare", domainthread.ThreadInfo{ID: "a", SpaceID: rig.SpaceID}, [3]string{}},
		{"turn", domainthread.ThreadInfo{ID: "b", SpaceID: rig.SpaceID, LastTurn: &turn}, [3]string{rig.TurnID, "", ""}},
		{"move and failure", domainthread.ThreadInfo{ID: "c", SpaceID: rig.SpaceID, PendingMove: &pending, MoveFailed: &failed}, [3]string{"", pending, failed}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}

func TestThreadViewGetReportsAMissingThread(t *testing.T) {
	if _, err := rig.New(t).Deps().Threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}

func TestThreadViewMoveCarriesThePreparedAction(t *testing.T) {
	r := rig.New(t)
	if err := r.Deps().Threads.Move(rig.ThreadID, "folder-key", "git.action", rig.CutValues); err != nil {
		t.Fatalf("Move: %v", err)
	}
	moves := r.Host.Threads.Moves()
	rig.RequireEqual(t, len(moves), 1)
	rig.RequireEqual(t, [3]string{moves[0].Folder, *moves[0].Prepare, *moves[0].PrepareValues}, [3]string{"folder-key", "git.action", rig.CutValues})
	if err := r.Deps().Threads.Move("none", "folder-key", "a", "{}"); err == nil {
		t.Fatal("Move of a missing thread succeeded")
	}
}
