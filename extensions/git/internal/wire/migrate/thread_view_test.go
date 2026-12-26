package migrate_test

import (
	"errors"
	"reflect"
	"testing"

	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	turn "github.com/char2cs/crowbar/extensions/git/internal/host/thread/turn"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/thread"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/migrate"
)

type movedThread struct {
	id            string
	folder        string
	prepare       *string
	prepareValues *string
}

type scriptedThreads struct {
	found state.Thread
	err   error
	moved []movedThread
}

func (s *scriptedThreads) Get(string) (
	found state.Thread,
	err error,
) {
	return s.found, s.err
}

func (s *scriptedThreads) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	s.moved = append(s.moved, movedThread{id: id, folder: folder, prepare: prepare, prepareValues: prepareValues})
	return s.err
}

func text(value string) *string {
	return &value
}

type getCase struct {
	name      string
	host      *scriptedThreads
	want      thread.Thread
	wantFound bool
	wantErr   error
}

func (tc getCase) run(t *testing.T) {
	got, found, err := wire.NewDeps(wire.Ports{Threads: tc.host}).Threads.Get("thread-1")
	if !errors.Is(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
	if found != tc.wantFound {
		t.Fatalf("found = %v, want %v", found, tc.wantFound)
	}
	if !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("got %+v, want %+v", got, tc.want)
	}
}

func TestThreadGetMapsTheHostThread(t *testing.T) {
	errDown := errors.New("down")
	cases := []getCase{
		{
			name: "idle thread",
			host: &scriptedThreads{found: state.Thread{SpaceID: "s", LastTurn: &turn.Turn{ID: "t1"}}},
			want: thread.Thread{SpaceID: "s", LastTurn: "t1"}, wantFound: true,
		},
		{
			name: "pending move",
			host: &scriptedThreads{found: state.Thread{SpaceID: "s", PendingMove: text("folder-1")}},
			want: thread.Thread{SpaceID: "s", PendingMove: "folder-1"}, wantFound: true,
		},
		{name: "unknown thread", host: &scriptedThreads{err: problem.Error{Kind: problem.KindNotFound}}},
		{name: "host failure", host: &scriptedThreads{err: errDown}, wantErr: errDown},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestThreadMovePassesPrepareAndValues(t *testing.T) {
	host := &scriptedThreads{}
	err := wire.NewDeps(wire.Ports{Threads: host}).Threads.Move("thread-1", "folder-1", "git.branch-out-cut", `{"branch":"feat"}`)
	want := []movedThread{{
		id: "thread-1", folder: "folder-1", prepare: text("git.branch-out-cut"), prepareValues: text(`{"branch":"feat"}`),
	}}
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	if !reflect.DeepEqual(host.moved, want) {
		t.Fatalf("moved %+v, want %+v", host.moved, want)
	}
}
