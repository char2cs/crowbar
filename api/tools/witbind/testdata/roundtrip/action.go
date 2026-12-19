//go:build roundtrip

package roundtrip

import (
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func followUps() map[string]*bindings.FollowUp {
	followUp := func(value bindings.FollowUp) *bindings.FollowUp { return &value }
	return map[string]*bindings.FollowUp{
		"none": nil,
		"open-ide-tab": followUp(bindings.FollowUpOpenIdeTab{
			Value: bindings.Tuple2[string, []bindings.Tuple2[string, string]]{
				F0: "diff",
				F1: []bindings.Tuple2[string, string]{pair("a", "b")},
			},
		}),
		"open-thread":     followUp(bindings.FollowUpOpenThread{Value: "t"}),
		"enter-folder":    followUp(bindings.FollowUpEnterFolder{Value: "f"}),
		"reveal-folder":   followUp(bindings.FollowUpRevealFolder{Value: "f"}),
		"show-panel":      followUp(bindings.FollowUpShowPanel{Value: "p"}),
		"open-new-thread": followUp(bindings.FollowUpOpenNewThread{Value: bindings.NewThreadOpen{Parent: "pk", Mode: "m"}}),
		"attach":          followUp(bindings.FollowUpAttach{Value: pair("a", "b")}),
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

func ActionResultFor(id string) bindings.ActionResult {
	return bindings.ActionResult{Value: `{"ok":true}`, Then: followUps()[id]}
}
