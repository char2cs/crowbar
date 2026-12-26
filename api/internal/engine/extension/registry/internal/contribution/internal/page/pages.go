package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func IDETabFrom(
	declared manifest.IDETab,
) IDETab {
	return IDETab{
		ID:    declared.ID,
		Title: declared.Title,
		Icon:  declared.Icon,
		Entry: declared.Entry,
		When:  declared.When,
	}
}

func ViewFrom(
	declared manifest.View,
) View {
	return View{ID: declared.ID, Entry: declared.Entry, For: declared.For}
}

func SidebarFrom(
	declared manifest.Sidebar,
) Sidebar {
	return Sidebar{
		ID:    declared.ID,
		Title: declared.Title,
		Icon:  declared.Icon,
		Entry: declared.Entry,
		When:  declared.When,
	}
}
