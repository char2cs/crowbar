//go:build roundtrip

package roundtrip

import (
	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

func ToolResult() rttypes.ToolResult {
	return rttypes.ToolResult{
		Text: "out",
		Images: []rtabi.Tuple2[string, []uint8]{
			{F0: "a.png", F1: []uint8{0, 1, 255}},
			{F0: "b"},
		},
		IsError: true,
	}
}

func ToolOutcomeFor(name string) rttypes.ToolOutcome {
	if name == "pending" {
		return rttypes.ToolOutcomePending{Value: "wait-1"}
	}
	return rttypes.ToolOutcomeDone{Value: ToolResult()}
}
