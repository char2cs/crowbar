package codec_test

import (
	"reflect"
	"testing"
	"unsafe"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/codec"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"

	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/turn"
	domainthread "github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

type decodeCase struct {
	name      string
	fakeState string
	state     state.State
	status    string
	want      turn.Status
}

func (c decodeCase) run(t *testing.T) {
	_, reader, _, host := fake.NewThreadPort(t.TempDir())
	host.Threads.Seed(domainthread.Info{
		ID: "t1", SpaceID: "s1", Title: "title", Provider: "claude", State: c.fakeState,
		LastTurn:    &domainturn.Info{ID: "turn-1", Status: c.status, Text: text("reply")},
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
	_, reader, _, host := fake.NewThreadPort(t.TempDir())
	host.Threads.Seed(domainthread.Info{ID: "t1", SpaceID: "s1", State: "ready"}, "wt:/a")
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

func TestDecodingThreadsReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	info := types.ThreadInfo{
		ID:          handed("id"),
		SpaceID:     handed("space"),
		FolderID:    cm.Some(handed("folder")),
		Title:       handed("title"),
		Provider:    handed("provider"),
		LastTurn:    cm.Some(types.TurnInfo{ID: handed("turn"), Text: cm.Some(handed("said"))}),
		PendingMove: cm.Some(types.FolderKey(handed("move"))),
		MoveFailed:  cm.Some(handed("why")),
	}
	decoded := codec.DecodeThreads(freed.release, cm.ToList([]types.ThreadInfo{info}))
	if len(decoded) != 1 || decoded[0].Title != "title" {
		t.Fatalf("decoded = %+v", decoded)
	}
	freed.requireOnce(t, 10)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
