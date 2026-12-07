package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckReferences(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "rename handler not declared", change: func(s *contribution.Set) { s.Folders.Rename = "git.ghost" }, key: "contributes.folders.rename"},
		{name: "icon handler not declared", change: func(s *contribution.Set) { s.Folders.Icon = "git.ghost" }, key: "contributes.folders.icon"},
		{name: "remove handler not declared", change: func(s *contribution.Set) { s.Folders.Remove = "git.ghost" }, key: "contributes.folders.remove"},
		{name: "on-close not declared", change: func(s *contribution.Set) { s.Actions[0].Opens.OnClose = "git.ghost" }, key: "contributes.actions[0].opens.on-close"},
		{name: "attachment open not declared", change: func(s *contribution.Set) { s.AttachmentTypes[0].Open = "git.ghost" }, key: "contributes.attachment-types[0].open"},
		{name: "attachment without id", change: func(s *contribution.Set) { s.AttachmentTypes[0].ID = "" }, key: "contributes.attachment-types[0].id"},
	})
}
