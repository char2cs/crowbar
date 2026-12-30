package page

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func IDETabFrom(
	declared manifest.IDETab,
) IDETab {
	return IDETab{
		ID:     declared.ID,
		Title:  declared.Title,
		Icon:   declared.Icon,
		Entry:  declared.Entry,
		When:   declared.When,
		Fixed:  declared.Fixed,
		Narrow: declared.Narrow,
	}
}

func ViewFrom(
	declared manifest.View,
) (
	view View,
) {
	view = View{ID: declared.ID, Entry: declared.Entry, For: declared.For, Narrow: declared.Narrow}
	if declared.PageShare != nil {
		view.PageShare = *declared.PageShare
	}
	return view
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
