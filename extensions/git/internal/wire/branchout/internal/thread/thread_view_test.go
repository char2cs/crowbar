package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	turn "github.com/char2cs/crowbar/extensions/git/internal/host/thread/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/thread"
)

const (
	spaceID   = "space-1"
	threadID  = "thread-1"
	turnID    = "turn-1"
	cutValues = `{"branch":"feat"}`
)

type getCase struct {
	name string
	info domainthread.Info
	want [3]string
}

func (tc getCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		host := fake.NewHost(t.TempDir())
		host.Threads.Seed(tc.info, "")
		got, err := thread.New(hostThreads{host: host}).Get(tc.info.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if gotValues := [3]string{got.LastTurn, got.PendingMove, got.MoveFailed}; gotValues != tc.want {
			t.Fatalf("Get = %v, want %v", gotValues, tc.want)
		}
	}
}

func TestThreadViewGetFlattensTheHostThread(t *testing.T) {
	pending, failed := "repo:/r/wt:/w", "boom"
	lastTurn := domainturn.Info{ID: turnID}
	cases := []getCase{
		{"bare", domainthread.Info{ID: "a", SpaceID: spaceID}, [3]string{}},
		{"turn", domainthread.Info{ID: "b", SpaceID: spaceID, LastTurn: &lastTurn}, [3]string{turnID, "", ""}},
		{"move and failure", domainthread.Info{ID: "c", SpaceID: spaceID, PendingMove: &pending, MoveFailed: &failed}, [3]string{"", pending, failed}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}

func TestThreadViewGetReportsAMissingThread(t *testing.T) {
	if _, err := thread.New(hostThreads{host: fake.NewHost(t.TempDir())}).Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}

func TestThreadViewMoveCarriesThePreparedAction(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Threads.Seed(domainthread.Info{ID: threadID, SpaceID: spaceID}, "")
	threads := thread.New(hostThreads{host: host})
	if err := threads.Move(threadID, "folder-key", "git.action", cutValues); err != nil {
		t.Fatalf("Move: %v", err)
	}
	moves := host.Threads.Moves()
	if len(moves) != 1 {
		t.Fatalf("moves = %d, want 1", len(moves))
	}
	if got := [3]string{moves[0].Folder, *moves[0].Prepare, *moves[0].PrepareValues}; got != [3]string{"folder-key", "git.action", cutValues} {
		t.Fatalf("move = %v", got)
	}
	if err := threads.Move("none", "folder-key", "a", "{}"); err == nil {
		t.Fatal("Move of a missing thread succeeded")
	}
}

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) Get(id string) (
	found state.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	if err != nil {
		return state.Thread{}, err
	}
	found = state.Thread{ID: info.ID, SpaceID: info.SpaceID, PendingMove: info.PendingMove, MoveFailed: info.MoveFailed}
	if info.LastTurn != nil {
		found.LastTurn = &turn.Turn{ID: info.LastTurn.ID}
	}
	return found, nil
}

func (h hostThreads) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	return h.host.Threads.Move(id, folder, prepare, prepareValues)
}
