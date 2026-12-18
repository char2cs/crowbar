//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type threadsFake struct{ v *Verifier }

func threadSpec() rttypes.ThreadSpec {
	return rttypes.ThreadSpec{SpaceId: "space-1", Folder: "fk", Prompt: ptr("p")}
}

func threadInfo(
	id string,
	state rttypes.ThreadState,
	status rttypes.TurnStatus,
) rttypes.ThreadInfo {
	return rttypes.ThreadInfo{
		Id:       id,
		SpaceId:  "space-1",
		Title:    "T",
		Provider: "claude",
		State:    state,
		LastTurn: &rttypes.TurnInfo{Id: "turn-" + id, Status: status},
	}
}

func firstThread() rttypes.ThreadInfo {
	info := threadInfo("t1", rttypes.ThreadStateRunning, rttypes.TurnStatusDone)
	info.FolderId = ptr("f")
	info.PendingMove = ptr("pm")
	info.LastTurn.Text = ptr("x")
	return info
}

func threadList() []rttypes.ThreadInfo {
	second := threadInfo("t2", rttypes.ThreadStatePending, rttypes.TurnStatusRunning)
	second.MoveFailed = ptr("bad")
	fourth := threadInfo("t4", rttypes.ThreadStateFailed, rttypes.TurnStatusCancelled)
	fourth.LastTurn = nil
	return []rttypes.ThreadInfo{
		firstThread(),
		second,
		threadInfo("t3", rttypes.ThreadStateReady, rttypes.TurnStatusFailed),
		fourth,
	}
}

func (f threadsFake) Create(
	_ context.Context,
	spec rttypes.ThreadSpec,
) (
	rtabi.Result[string, rttypes.Error],
	error,
) {
	return reply(f.v, "threads.create", spec, threadSpec(), "t1")
}

func (f threadsFake) List(
	_ context.Context,
	folder string,
) (
	rtabi.Result[[]rttypes.ThreadInfo, rttypes.Error],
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
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	got := []any{id, folder, prepare, prepareValues}
	return replyUnit(f.v, "threads.move", got, []any{"t1", "fk", ptr("prep"), ptr("{}")})
}

func (f threadsFake) Get(
	_ context.Context,
	id string,
) (
	rtabi.Result[rttypes.ThreadInfo, rttypes.Error],
	error,
) {
	return reply(f.v, "threads.get", id, "t1", firstThread())
}

func (f threadsFake) Post(
	_ context.Context,
	id string,
	text string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "threads.post", []string{id, text}, []string{"t1", "hi"})
}

func (f threadsFake) Delete(
	_ context.Context,
	id string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "threads.delete", id, "t1")
}
