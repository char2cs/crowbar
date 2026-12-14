package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestListMapsEveryRecord(t *testing.T) {
	t.Parallel()
	staged := registry.Record{}.Current
	staged.Version = "2.0.0"
	record := &registry.Record{ID: "demo", Desired: "enabled", State: "idle", Reason: "why", Staged: &staged, InstallID: "install-1"}
	record.Current.Version = "1.0.0"
	record.Current.Digest = "abc"
	manager := newRig(&fakeLife{record: record})

	views, err := manager.installs.List(context.Background())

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
	manager := newRig(&fakeLife{record: &registry.Record{ID: "demo"}})

	views, err := manager.installs.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, views[0].StagedVersion)
}

func TestListWithoutADeclaredEntryHasEmptyAuthorAddsAndTools(t *testing.T) {
	t.Parallel()
	manager := newRig(&fakeLife{record: &registry.Record{ID: "demo"}})

	views, err := manager.installs.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, views[0].Author)
	assert.NotNil(t, views[0].Adds)
	assert.Empty(t, views[0].Adds)
	assert.NotNil(t, views[0].Tools)
	assert.Empty(t, views[0].Tools)
}
