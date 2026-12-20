package installation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/internal/spy"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestListMapsEveryRecord(t *testing.T) {
	t.Parallel()
	staged := registry.Record{}.Current
	staged.Version = "2.0.0"
	record := &registry.Record{ID: "demo", Desired: "enabled", State: "idle", Reason: "why", Staged: &staged, InstallID: "install-1"}
	record.Current.Version = "1.0.0"
	record.Current.Digest = "abc"
	manager := spy.NewRig(&spy.FakeLife{Record: record})

	views, err := manager.Installs.List(context.Background())

	require.NoError(t, err)
	require.Len(t, views, 1)
	assert.Equal(t, "demo", views[0].ID)
	assert.Equal(t, "enabled", views[0].Desired)
	assert.Equal(t, "idle", views[0].State)
	assert.Equal(t, "why", views[0].Reason)
	assert.Equal(t, "1.0.0", views[0].Version)
	assert.Equal(t, "abc", views[0].Digest)
	assert.Equal(t, "install-1", views[0].InstallID)
	assert.Equal(t, "2.0.0", views[0].StagedVersion)
}

func TestListWithoutStagedLeavesItEmpty(t *testing.T) {
	t.Parallel()
	manager := spy.NewRig(&spy.FakeLife{Record: &registry.Record{ID: "demo"}})

	views, err := manager.Installs.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, views[0].StagedVersion)
}

func TestListWithoutADeclaredEntryHasEmptyAuthorAddsAndTools(t *testing.T) {
	t.Parallel()
	manager := spy.NewRig(&spy.FakeLife{Record: &registry.Record{ID: "demo"}})

	views, err := manager.Installs.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, views[0].Author)
	assert.NotNil(t, views[0].Adds)
	assert.Empty(t, views[0].Adds)
	assert.NotNil(t, views[0].Tools)
	assert.Empty(t, views[0].Tools)
}

func TestListCarriesTheRegistryEntry(t *testing.T) {
	t.Parallel()
	entry := registry.Entry{ID: "demo", Author: "Crowbar"}
	set := &entry.Contributions
	set.Folders.Owner = true
	set.Decorations = []string{"badge"}
	set.Actions = []registry.Action{{ID: "demo.go", Label: "Go"}}
	set.IDETabs = spy.One(set.IDETabs)
	set.IDETabs[0].Title = "Tab"
	set.Views = spy.One(set.Views)
	set.Views[0].ID = "view"
	set.Sidebars = spy.One(set.Sidebars)
	set.Sidebars[0].Title = "Side"
	set.Modals = spy.One(set.Modals)
	set.Modals[0].Title = "Modal"
	set.Commands = spy.One(set.Commands)
	set.Commands[0].Title = "Command"
	set.AttachmentTypes = spy.One(set.AttachmentTypes)
	set.AttachmentTypes[0].Title = "Attachment"
	set.BlockRenderers = spy.One(set.BlockRenderers)
	set.BlockRenderers[0].Lang = "mermaid"
	set.Settings = []registry.Setting{{Key: "demo.on", Title: "On"}}
	set.SettingsPage = "ui/index.html#settings"
	set.Tools = []registry.Tool{{Name: "demo_run", Description: "Runs demo"}}
	manager := spy.NewRig(&spy.FakeLife{Record: &registry.Record{ID: "demo"}, Declared: &entry})

	views, err := manager.Installs.List(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "Crowbar", views[0].Author)
	assert.Equal(t, []model.ExtensionAdd{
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
	}, views[0].Adds)
	assert.Equal(t, []model.ExtensionTool{{Name: "demo_run", Description: "Runs demo"}}, views[0].Tools)
}
