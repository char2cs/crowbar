package codec_test

import (
	"reflect"
	"testing"

	threadfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/thread"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/turn"
)

type decodeCase struct {
	name      string
	fakeState string
	state     state.State
	status    string
	want      turn.Status
}

func (c decodeCase) run(t *testing.T) {
	_, reader, _, host := threadfake.NewPort(t.TempDir())
	host.Threads.Seed(domainthread.ThreadInfo{
		ID: "t1", SpaceID: "s1", Title: "title", Provider: "claude", State: c.fakeState,
		LastTurn:    &domainturn.TurnInfo{ID: "turn-1", Status: c.status, Text: text("reply")},
		PendingMove: text("wt:/b"), MoveFailed: text("nope"),
	}, "wt:/a")
	found, err := reader.Get("t1")
	requireNoError(t, err)
	want := state.Thread{
		ID: "t1", SpaceID: "s1", Title: "title", Provider: "claude", State: c.state,
		LastTurn:    &turn.Turn{ID: "turn-1", Status: c.want, Text: text("reply")},
		PendingMove: text("wt:/b"), MoveFailed: text("nope"),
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
	_, reader, _, host := threadfake.NewPort(t.TempDir())
	host.Threads.Seed(domainthread.ThreadInfo{ID: "t1", SpaceID: "s1", State: "ready"}, "wt:/a")
	found, err := reader.Get("t1")
	requireNoError(t, err)
	want := state.Thread{ID: "t1", SpaceID: "s1", State: state.Ready}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("thread = %+v, want %+v", found, want)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func text(value string) *string {
	return &value
}
