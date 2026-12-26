package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func one[T any](
	_ []T,
) []T {
	return make([]T, 1)
}

func TestListCarriesTheRegistryEntry(t *testing.T) {
	t.Parallel()
	entry := registry.Entry{ID: "demo", Author: "Crowbar"}
	set := &entry.Contributions
	set.Folders.Owner = true
	set.Decorations = []string{"badge"}
	set.Actions = []registry.Action{{ID: "demo.go", Label: "Go"}}
	set.IDETabs = one(set.IDETabs)
	set.IDETabs[0].Title = "Tab"
	set.Views = one(set.Views)
	set.Views[0].ID = "view"
	set.Sidebars = one(set.Sidebars)
	set.Sidebars[0].Title = "Side"
	set.Modals = one(set.Modals)
	set.Modals[0].Title = "Modal"
	set.Commands = one(set.Commands)
	set.Commands[0].Title = "Command"
	set.AttachmentTypes = one(set.AttachmentTypes)
	set.AttachmentTypes[0].Title = "Attachment"
	set.BlockRenderers = one(set.BlockRenderers)
	set.BlockRenderers[0].Lang = "mermaid"
	set.Settings = []registry.Setting{{Key: "demo.on", Title: "On"}}
	set.SettingsPage = "ui/index.html#settings"
	set.Tools = []registry.Tool{{Name: "demo_run", Description: "Runs demo"}}
	got := view.Of(&registry.Record{ID: "demo"}, entry)

	assert.Equal(t, "Crowbar", got.Author)
	assert.Equal(t, []extensionview.Add{
		{Kind: "folder", Title: "owner"},
		{Kind: "decoration", Title: "badge"},
		{Kind: "action", Title: "Go"},
		{Kind: "ide-tab", Title: "Tab"},
		{Kind: "view", Title: "view"},
		{Kind: "sidebar", Title: "Side"},
		{Kind: "modal", Title: "Modal"},
		{Kind: "command", Title: "Command"},
		{Kind: "attachment-type", Title: "Attachment"},
		{Kind: "block-renderer", Title: "mermaid"},
		{Kind: "setting", Title: "On"},
		{Kind: "setting-page", Title: "ui/index.html#settings"},
	}, got.Adds)
	assert.Equal(t, []extensionview.Tool{{Name: "demo_run", Description: "Runs demo"}}, got.Tools)
}
