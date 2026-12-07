//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type callsFake struct{ v *Verifier }

func (f callsFake) Pending(
	_ context.Context,
	timeoutMs uint64,
	onTimeout bindings.ToolResult,
	topic string,
) (
	string,
	error,
) {
	got := []any{timeoutMs, onTimeout, topic}
	f.v.matches("calls.pending", got, []any{folderRevision, ToolResult(), "topic"})
	return "wait-1", nil
}

func (f callsFake) Complete(
	_ context.Context,
	waitID string,
	value bindings.ToolResult,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "calls.complete", []any{waitID, value}, []any{"wait-1", ToolResult()})
}

func (f callsFake) List(
	_ context.Context,
	topic string,
) (
	[]string,
	error,
) {
	f.v.matches("calls.list", topic, "topic")
	return []string{"wait-1", "wait-2"}, nil
}

func (f callsFake) Fail(
	_ context.Context,
	waitID string,
	reason string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "calls.fail", []string{waitID, reason}, []string{"wait-1", "why"})
}
