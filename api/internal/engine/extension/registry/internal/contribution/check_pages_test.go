package contribution_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestCheckPages(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "tab without title", change: func(s *contribution.Set) { s.IDETabs[0].Title = "" }, key: "contributes.ide-tabs[0].title"},
		{name: "tab without entry", change: func(s *contribution.Set) { s.IDETabs[0].Entry = "" }, key: "contributes.ide-tabs[0].entry"},
		{name: "tab with unknown when", change: func(s *contribution.Set) { s.IDETabs[0].When = "space" }, key: "contributes.ide-tabs[0].when"},
		{name: "duplicate tab", change: func(s *contribution.Set) { s.IDETabs = append(s.IDETabs, s.IDETabs[0]) }, key: "contributes.ide-tabs"},
		{name: "view for an unknown kind", change: func(s *contribution.Set) { s.Views[0].For = "space" }, key: "contributes.views[0].for"},
		{name: "view without a kind", change: func(s *contribution.Set) { s.Views[0].For = "" }, key: "contributes.views[0].for"},
		{name: "view without entry", change: func(s *contribution.Set) { s.Views[0].Entry = "" }, key: "contributes.views[0].entry"},
		{name: "two thread views", change: func(s *contribution.Set) {
			s.Views = []contribution.View{
				{ID: "a", Entry: "ui/index.html#a", For: "thread"},
				{ID: "b", Entry: "ui/index.html#b", For: "thread"},
			}
		}, key: "contributes.views"},
		{name: "duplicate view", change: func(s *contribution.Set) { s.Views = append(s.Views, s.Views[0]) }, key: "contributes.views"},
		{name: "sidebar without icon", change: func(s *contribution.Set) { s.Sidebars[0].Icon = "" }, key: "contributes.sidebars[0].icon"},
		{name: "duplicate sidebar", change: func(s *contribution.Set) { s.Sidebars = append(s.Sidebars, s.Sidebars[0]) }, key: "contributes.sidebars"},
	})
}
