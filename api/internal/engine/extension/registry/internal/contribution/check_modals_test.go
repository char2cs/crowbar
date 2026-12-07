package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckModals(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "no id", change: func(s *contribution.Set) { s.Modals[0].ID = ""; s.Actions[0].Opens = nil }, key: "contributes.modals[0].id"},
		{name: "no entry", change: func(s *contribution.Set) { s.Modals[0].Entry = "" }, key: "contributes.modals[0].entry"},
		{name: "unknown size", change: func(s *contribution.Set) { s.Modals[0].Size = "huge" }, key: "contributes.modals[0].size"},
		{name: "unknown param", change: func(s *contribution.Set) { s.Modals[0].Params = []string{"file"} }, key: "contributes.modals[0].params"},
		{name: "repeated param", change: func(s *contribution.Set) { s.Modals[0].Params = []string{"folder", "folder"} }, key: "contributes.modals[0].params"},
		{name: "duplicate modal", change: func(s *contribution.Set) { s.Modals = append(s.Modals, s.Modals[0]) }, key: "contributes.modals"},
	})
}
