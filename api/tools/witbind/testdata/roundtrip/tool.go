//go:build roundtrip

package roundtrip

import (
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func ToolResult() bindings.ToolResult {
	return bindings.ToolResult{
		Text: "out",
		Images: []bindings.Tuple2[string, []uint8]{
			{F0: "a.png", F1: []uint8{0, 1, 255}},
			{F0: "b"},
		},
		IsError: true,
	}
}

func ToolOutcomeFor(name string) bindings.ToolOutcome {
	if name == "pending" {
		return bindings.ToolOutcomePending{Value: "wait-1"}
	}
	return bindings.ToolOutcomeDone{Value: ToolResult()}
}
