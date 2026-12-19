package codec_test

import (
	"reflect"
	"testing"

	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/turn"
)

type decodeCase struct {
	name      string
	fakeState string
	state     state.State
	status    string
	want      turn.Status
}

func (c decodeCase) run(t *testing.T) {
	port, host := rootfix.NewPort(t)
	host.Threads.Seed(domainthread.ThreadInfo{
		ID: "t1", SpaceID: "s1", Title: "title", Provider: "claude", State: c.fakeState,
		LastTurn:    &domainturn.TurnInfo{ID: "turn-1", Status: c.status, Text: rootfix.Text("reply")},
		PendingMove: rootfix.Text("wt:/b"), MoveFailed: rootfix.Text("nope"),
	}, "wt:/a")
	found, err := port.Get("t1")
	rootfix.RequireNoError(t, err)
	want := state.Thread{
		ID: "t1", SpaceID: "s1", Title: "title", Provider: "claude", State: c.state,
		LastTurn:    &turn.Turn{ID: "turn-1", Status: c.want, Text: rootfix.Text("reply")},
		PendingMove: rootfix.Text("wt:/b"), MoveFailed: rootfix.Text("nope"),
	}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("thread = %+v, want %+v", found, want)
	}
}

func TestGetDecodesEveryField(t *testing.T) {
	cases := []decodeCase{
		{name: "pending", fakeState: "pending", state: state.Pending, status: "running", want: turn.Running},
		{name: "ready", fakeState: "ready", state: state.Ready, status: "done", want: turn.Done},
		{name: "running", fakeState: "running", state: state.Running, status: "failed", want: turn.Failed},
		{name: "failed", fakeState: "failed", state: state.Failed, status: "cancelled", want: turn.Cancelled},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestGetDecodesAbsentOptionals(t *testing.T) {
	port, host := rootfix.NewPort(t)
	host.Threads.Seed(domainthread.ThreadInfo{ID: "t1", SpaceID: "s1", State: "ready"}, "wt:/a")
	found, err := port.Get("t1")
	rootfix.RequireNoError(t, err)
	want := state.Thread{ID: "t1", SpaceID: "s1", State: state.Ready}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("thread = %+v, want %+v", found, want)
	}
}
