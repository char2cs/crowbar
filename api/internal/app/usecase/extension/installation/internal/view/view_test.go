package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestListMapsEveryRecord(t *testing.T) {
	t.Parallel()
	staged := registry.Record{}.Current
	staged.Version = "2.0.0"
	record := &registry.Record{ID: "demo", Desired: "enabled", State: "idle", Reason: "why", Staged: &staged, InstallID: "install-1"}
	record.Current.Version = "1.0.0"
	record.Current.Digest = "abc"
	got := view.Of(record, registry.Entry{})

	assert.Equal(t, "demo", got.ID)
	assert.Equal(t, "enabled", got.Desired)
	assert.Equal(t, "idle", got.State)
	assert.Equal(t, "why", got.Reason)
	assert.Equal(t, "1.0.0", got.Version)
	assert.Equal(t, "abc", got.Digest)
	assert.Equal(t, "install-1", got.InstallID)
	assert.Equal(t, "2.0.0", got.StagedVersion)
}

func TestListNamesAnExtensionThatIsOffByItsManifest(t *testing.T) {
	t.Parallel()
	got := view.Of(&registry.Record{ID: "demo", Desired: "disabled", State: "off"}, registry.Entry{Name: "Demo"})

	assert.Equal(t, "Demo", got.Name)
}

func TestListWithoutStagedLeavesItEmpty(t *testing.T) {
	t.Parallel()
	got := view.Of(&registry.Record{ID: "demo"}, registry.Entry{})

	assert.Empty(t, got.StagedVersion)
}

func TestListWithoutADeclaredEntryHasEmptyAuthorAddsAndTools(t *testing.T) {
	t.Parallel()
	got := view.Of(&registry.Record{ID: "demo"}, registry.Entry{})

	assert.Empty(t, got.Author)
	assert.NotNil(t, got.Adds)
	assert.Empty(t, got.Adds)
	assert.NotNil(t, got.Tools)
	assert.Empty(t, got.Tools)
}

func TestListDescribesAnExtensionByItsManifest(t *testing.T) {
	t.Parallel()
	got := view.Of(&registry.Record{ID: "demo", Desired: "disabled", State: "off"}, registry.Entry{Description: "Does demo things."})

	assert.Equal(t, "Does demo things.", got.Description)
}

func TestListTellsWhatCameWithCrowbar(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		bundled bool
	}{
		{name: "one that came with Crowbar", bundled: true},
		{name: "one somebody installed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := view.Of(&registry.Record{ID: "git", Bundled: tt.bundled}, registry.Entry{})

			assert.Equal(t, tt.bundled, got.Bundled)
		})
	}
}
