//go:build roundtrip

package fixture

import (
	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"
)

func followUps() map[string]*rttypes.FollowUp {
	followUp := func(value rttypes.FollowUp) *rttypes.FollowUp { return &value }
	return map[string]*rttypes.FollowUp{
		"none": nil,
		"open-ide-tab": followUp(rttypes.FollowUpOpenIdeTab{
			Value: rtabi.Tuple2[string, []rtabi.Tuple2[string, string]]{
				F0: "diff",
				F1: []rtabi.Tuple2[string, string]{verify.Pair("a", "b")},
			},
		}),
		"open-thread":     followUp(rttypes.FollowUpOpenThread{Value: "t"}),
		"enter-folder":    followUp(rttypes.FollowUpEnterFolder{Value: "f"}),
		"reveal-folder":   followUp(rttypes.FollowUpRevealFolder{Value: "f"}),
		"show-panel":      followUp(rttypes.FollowUpShowPanel{Value: "p"}),
		"open-new-thread": followUp(rttypes.FollowUpOpenNewThread{Value: rttypes.NewThreadOpen{Parent: "pk", Mode: "m"}}),
		"attach":          followUp(rttypes.FollowUpAttach{Value: verify.Pair("a", "b")}),
	}
}

func ActionIDs() []string {
	return []string{
		"none",
		"open-ide-tab",
		"open-thread",
		"enter-folder",
		"reveal-folder",
		"show-panel",
		"open-new-thread",
		"attach",
	}
}

func ActionResultFor(id string) rttypes.ActionResult {
	return rttypes.ActionResult{Value: `{"ok":true}`, Then: followUps()[id]}
}
