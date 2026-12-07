package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckActions(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "no surface", change: func(s *contribution.Set) { s.Actions[0].Surface = "" }, key: "contributes.actions[0].surface"},
		{name: "unknown surface", change: func(s *contribution.Set) { s.Actions[0].Surface = "toolbar" }, key: "contributes.actions[0].surface"},
		{name: "no placement", change: func(s *contribution.Set) { s.Actions[0].Placement = "" }, key: "contributes.actions[0].placement"},
		{name: "no state rule", change: func(s *contribution.Set) { s.Actions[0].On = "" }, key: "contributes.actions[0].on"},
		{name: "unknown state rule", change: func(s *contribution.Set) { s.Actions[0].On = "never" }, key: "contributes.actions[0].on"},
		{name: "no label", change: func(s *contribution.Set) { s.Actions[1].Label = " " }, key: "contributes.actions[1].label"},
		{name: "duplicate id", change: func(s *contribution.Set) { s.Actions[3].ID = "git.discard" }, key: "contributes.actions"},
		{name: "id repeated by a handler", change: func(s *contribution.Set) { s.Handlers = append(s.Handlers, "git.lock") }, key: "contributes.actions"},
		{name: "parent depth beyond one", change: func(s *contribution.Set) { s.Actions[1].Parent = "git.sub" }, key: "contributes.actions[1].parent"},
		{name: "parent that is missing", change: func(s *contribution.Set) { s.Actions[2].Parent = "git.nothing" }, key: "contributes.actions[2].parent"},
		{name: "parent on another surface", change: func(s *contribution.Set) { s.Actions[2].Surface = "space" }, key: "contributes.actions[2].parent"},
		{name: "parent on a hover item", change: func(s *contribution.Set) { s.Actions[3].Parent = "git.lock" }, key: "contributes.actions[3].parent"},
		{name: "order names no core entry", change: func(s *contribution.Set) { s.Actions[4].Order = "before:nothing" }, key: "contributes.actions[4].order"},
		{name: "order without before", change: func(s *contribution.Set) { s.Actions[4].Order = "after:new-folder" }, key: "contributes.actions[4].order"},
		{name: "order on a row item", change: func(s *contribution.Set) { s.Actions[1].Order = "before:new-folder" }, key: "contributes.actions[1].order"},
		{name: "directory input without submit", change: func(s *contribution.Set) { s.Actions[4].Input.Submit = "" }, key: "contributes.actions[4].input.submit"},
		{name: "confirm without body", change: func(s *contribution.Set) { s.Actions[5].Confirm.Body = "" }, key: "contributes.actions[5].confirm.body"},
		{name: "confirm without label", change: func(s *contribution.Set) { s.Actions[5].Confirm.ConfirmLabel = "" }, key: "contributes.actions[5].confirm.confirm-label"},
	})
}
