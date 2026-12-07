//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type threadsFake struct{ v *Verifier }

func threadSpec() bindings.ThreadSpec {
	return bindings.ThreadSpec{SpaceId: "space-1", Folder: "fk", Prompt: ptr("p")}
}

func threadInfo(
	id string,
	state bindings.ThreadState,
	status bindings.TurnStatus,
) bindings.ThreadInfo {
	return bindings.ThreadInfo{
		Id:       id,
		SpaceId:  "space-1",
		Title:    "T",
		Provider: "claude",
		State:    state,
		LastTurn: &bindings.TurnInfo{Id: "turn-" + id, Status: status},
	}
}

func firstThread() bindings.ThreadInfo {
	info := threadInfo("t1", bindings.ThreadStateRunning, bindings.TurnStatusDone)
	info.FolderId = ptr("f")
	info.PendingMove = ptr("pm")
	info.LastTurn.Text = ptr("x")
	return info
}

func threadList() []bindings.ThreadInfo {
	second := threadInfo("t2", bindings.ThreadStatePending, bindings.TurnStatusRunning)
	second.MoveFailed = ptr("bad")
	fourth := threadInfo("t4", bindings.ThreadStateFailed, bindings.TurnStatusCancelled)
	fourth.LastTurn = nil
	return []bindings.ThreadInfo{
		firstThread(),
		second,
		threadInfo("t3", bindings.ThreadStateReady, bindings.TurnStatusFailed),
		fourth,
	}
}

func (f threadsFake) Create(
	_ context.Context,
	spec bindings.ThreadSpec,
) (
	bindings.Result[string, bindings.Error],
	error,
) {
	return reply(f.v, "threads.create", spec, threadSpec(), "t1")
}

func (f threadsFake) List(
	_ context.Context,
	folder string,
) (
	bindings.Result[[]bindings.ThreadInfo, bindings.Error],
	error,
) {
	return reply(f.v, "threads.list", folder, "fk", threadList())
}

func (f threadsFake) Move(
	_ context.Context,
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	got := []any{id, folder, prepare, prepareValues}
	return replyUnit(f.v, "threads.move", got, []any{"t1", "fk", ptr("prep"), ptr("{}")})
}

func (f threadsFake) Get(
	_ context.Context,
	id string,
) (
	bindings.Result[bindings.ThreadInfo, bindings.Error],
	error,
) {
	return reply(f.v, "threads.get", id, "t1", firstThread())
}

func (f threadsFake) Post(
	_ context.Context,
	id string,
	text string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "threads.post", []string{id, text}, []string{"t1", "hi"})
}

func (f threadsFake) Delete(
	_ context.Context,
	id string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "threads.delete", id, "t1")
}
