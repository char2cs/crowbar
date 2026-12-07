package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckDeclared(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "unknown decoration", change: func(s *contribution.Set) { s.Decorations = []string{"row.glow"} }, key: "contributes.decorations"},
		{name: "repeated decoration", change: func(s *contribution.Set) { s.Decorations = []string{"row.badges", "row.badges"} }, key: "contributes.decorations"},
		{name: "unknown slot", change: func(s *contribution.Set) { s.Slots = []string{"footer"} }, key: "contributes.slots"},
		{name: "unknown constraint", change: func(s *contribution.Set) { s.Constraints = []string{"copy"} }, key: "contributes.constraints"},
	})
}
