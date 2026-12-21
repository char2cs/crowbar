//go:build roundtrip

package store

import (
	"context"

	rtthreads "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/threads"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type threadsFake struct{ v *verify.Verifier }

func NewThreads(v *verify.Verifier) rtthreads.Host {
	return threadsFake{v: v}
}

func threadSpec() rttypes.ThreadSpec {
	return rttypes.ThreadSpec{SpaceId: "space-1", Folder: "fk", Prompt: verify.Ptr("p")}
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
	info.FolderId = verify.Ptr("f")
	info.PendingMove = verify.Ptr("pm")
	info.LastTurn.Text = verify.Ptr("x")
	return info
}

func threadList() []rttypes.ThreadInfo {
	second := threadInfo("t2", rttypes.ThreadStatePending, rttypes.TurnStatusRunning)
	second.MoveFailed = verify.Ptr("bad")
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
	return verify.Reply(f.v, "threads.create", spec, threadSpec(), "t1")
}

func (f threadsFake) List(
	_ context.Context,
	folder string,
) (
	rtabi.Result[[]rttypes.ThreadInfo, rttypes.Error],
	error,
) {
	return verify.Reply(f.v, "threads.list", folder, "fk", threadList())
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
	return verify.ReplyUnit(f.v, "threads.move", got, []any{"t1", "fk", verify.Ptr("prep"), verify.Ptr("{}")})
}

func (f threadsFake) Get(
	_ context.Context,
	id string,
) (
	rtabi.Result[rttypes.ThreadInfo, rttypes.Error],
	error,
) {
	return verify.Reply(f.v, "threads.get", id, "t1", firstThread())
}

func (f threadsFake) Post(
	_ context.Context,
	id string,
	text string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "threads.post", []string{id, text}, []string{"t1", "hi"})
}

func (f threadsFake) Delete(
	_ context.Context,
	id string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "threads.delete", id, "t1")
}
