package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckOpens(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "modal that is not declared", change: func(s *contribution.Set) { s.Actions[0].Opens.Modal = "ghost" }, key: "contributes.actions[0].opens.modal"},
		{name: "modal opened from a space item", change: func(s *contribution.Set) {
			s.Actions[4].Opens = &contribution.Opens{Modal: "discard"}
		}, key: "contributes.actions[4].opens.modal"},
		{name: "modal opened from a command", change: func(s *contribution.Set) {
			s.Commands[0].Opens = &contribution.Opens{Modal: "discard"}
		}, key: "contributes.commands[0].opens.modal"},
		{name: "ide tab that is not declared", change: func(s *contribution.Set) { s.Commands[0].Opens.IDETab = "ghost" }, key: "contributes.commands[0].opens.ide-tab"},
		{name: "sidebar that is not declared", change: func(s *contribution.Set) { s.Commands[1].Opens.Sidebar = "ghost" }, key: "contributes.commands[1].opens.sidebar"},
		{name: "unknown new thread mode", change: func(s *contribution.Set) { s.Actions[3].Opens.NewThread.Mode = "fork" }, key: "contributes.actions[3].opens.new-thread.mode"},
		{name: "two targets", change: func(s *contribution.Set) { s.Commands[0].Opens.Sidebar = "changes" }, key: "contributes.commands[0].opens"},
		{name: "no target", change: func(s *contribution.Set) { s.Commands[0].Opens = &contribution.Opens{} }, key: "contributes.commands[0].opens"},
		{name: "on-close without a modal", change: func(s *contribution.Set) { s.Actions[3].Opens.OnClose = "git.discard-done" }, key: "contributes.actions[3].opens"},
		{name: "when other than work-at-risk", change: func(s *contribution.Set) { s.Actions[0].Opens.When = "always" }, key: "contributes.actions[0].opens.when"},
	})
}
