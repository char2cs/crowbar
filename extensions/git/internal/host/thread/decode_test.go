package thread_test

import (
	"reflect"
	"testing"

	fakethread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type decodeCase struct {
	name      string
	fakeState string
	state     thread.State
	status    string
	want      thread.TurnStatus
}

func (c decodeCase) run(t *testing.T) {
	port, host := newPort(t)
	host.Threads.Seed(fakethread.ThreadInfo{
		ID: "t1", SpaceID: "s1", Title: "title", Provider: "claude", State: c.fakeState,
		LastTurn:    &turn.TurnInfo{ID: "turn-1", Status: c.status, Text: text("reply")},
		PendingMove: text("wt:/b"), MoveFailed: text("nope"),
	}, "wt:/a")
	found, err := port.Get("t1")
	requireNoError(t, err)
	want := thread.Thread{
		ID: "t1", SpaceID: "s1", Title: "title", Provider: "claude", State: c.state,
		LastTurn:    &thread.Turn{ID: "turn-1", Status: c.want, Text: text("reply")},
		PendingMove: text("wt:/b"), MoveFailed: text("nope"),
	}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("thread = %+v, want %+v", found, want)
	}
}

func TestGetDecodesEveryField(t *testing.T) {
	cases := []decodeCase{
		{name: "pending", fakeState: "pending", state: thread.StatePending, status: "running", want: thread.TurnRunning},
		{name: "ready", fakeState: "ready", state: thread.StateReady, status: "done", want: thread.TurnDone},
		{name: "running", fakeState: "running", state: thread.StateRunning, status: "failed", want: thread.TurnFailed},
		{name: "failed", fakeState: "failed", state: thread.StateFailed, status: "cancelled", want: thread.TurnCancelled},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestGetDecodesAbsentOptionals(t *testing.T) {
	port, host := newPort(t)
	host.Threads.Seed(fakethread.ThreadInfo{ID: "t1", SpaceID: "s1", State: "ready"}, "wt:/a")
	found, err := port.Get("t1")
	requireNoError(t, err)
	want := thread.Thread{ID: "t1", SpaceID: "s1", State: thread.StateReady}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("thread = %+v, want %+v", found, want)
	}
}
