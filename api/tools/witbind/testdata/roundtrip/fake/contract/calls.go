//go:build roundtrip

package contract

import (
	"context"

	rtcalls "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/calls"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type callsFake struct{ v *verify.Verifier }

func NewCalls(v *verify.Verifier) rtcalls.Host {
	return callsFake{v: v}
}

func (f callsFake) Pending(
	_ context.Context,
	timeoutMs uint64,
	onTimeout rttypes.ToolResult,
	topic string,
) (
	string,
	error,
) {
	got := []any{timeoutMs, onTimeout, topic}
	f.v.Matches("calls.pending", got, []any{fixture.FolderRevision, fixture.ToolResult(), "topic"})
	return "wait-1", nil
}

func (f callsFake) Complete(
	_ context.Context,
	waitID string,
	value rttypes.ToolResult,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "calls.complete", []any{waitID, value}, []any{"wait-1", fixture.ToolResult()})
}

func (f callsFake) List(
	_ context.Context,
	topic string,
) (
	[]string,
	error,
) {
	f.v.Matches("calls.list", topic, "topic")
	return []string{"wait-1", "wait-2"}, nil
}

func (f callsFake) Fail(
	_ context.Context,
	waitID string,
	reason string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "calls.fail", []string{waitID, reason}, []string{"wait-1", "why"})
}
