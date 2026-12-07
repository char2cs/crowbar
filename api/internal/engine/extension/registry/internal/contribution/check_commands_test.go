package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckCommands(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "bad id", change: func(s *contribution.Set) { s.Commands[0].ID = "git open" }, key: "contributes.commands[0].id"},
		{name: "no title", change: func(s *contribution.Set) { s.Commands[0].Title = "" }, key: "contributes.commands[0].title"},
		{name: "unknown when", change: func(s *contribution.Set) { s.Commands[0].When = "window" }, key: "contributes.commands[0].when"},
	})
}
