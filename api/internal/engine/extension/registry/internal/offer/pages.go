package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func ideTab(
	declared manifest.IDETab,
) contribution.IDETab {
	return contribution.IDETab{
		ID:    declared.ID,
		Title: declared.Title,
		Icon:  declared.Icon,
		Entry: declared.Entry,
		When:  declared.When,
	}
}

func view(
	declared manifest.View,
) contribution.View {
	return contribution.View{ID: declared.ID, Entry: declared.Entry, For: declared.For}
}

func sidebar(
	declared manifest.Sidebar,
) contribution.Sidebar {
	return contribution.Sidebar{
		ID:    declared.ID,
		Title: declared.Title,
		Icon:  declared.Icon,
		Entry: declared.Entry,
	}
}
