package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProvidersList_OffersTheShippedProviders(t *testing.T) {
	w := newWorld(t)

	offered, err := w.agent.Providers().List(t.Context())

	require.NoError(t, err)
	ids := make([]string, 0, len(offered))
	for _, p := range offered {
		ids = append(ids, p.ID)
	}
	assert.Contains(t, ids, claude)
}

func TestProvidersSetChoices_ChangesWhatChoicesReports(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.agent.Providers().SetChoices(t.Context(), []agent.ProviderPreference{
		{ProviderID: claude, Priority: 1, Disabled: true},
	}))
	choices, err := w.agent.Providers().Choices(t.Context())

	require.NoError(t, err)
	enabled := map[string]bool{}
	for _, p := range choices {
		enabled[p.ID] = p.Enabled
	}
	assert.False(t, enabled[claude])
}

func TestProvidersModels_ListsNothingBeforeDiscoveryRuns(t *testing.T) {
	w := newWorld(t)

	assert.Empty(t, w.agent.Providers().Models(claude))
}

func TestProvidersDefaultPermissionLevel_ReturnsWhatWasSet(t *testing.T) {
	w := newWorld(t)
	level := permission.PermissionLevels()[1]

	require.NoError(t, w.agent.Providers().SetDefaultPermissionLevel(t.Context(), level))
	got, err := w.agent.Providers().DefaultPermissionLevel(t.Context())

	require.NoError(t, err)
	assert.Equal(t, level, got)
}

func TestProvidersManifestFetch_FollowsTheSwitch(t *testing.T) {
	w := newWorld(t)
	initial, err := w.agent.Providers().ManifestFetch(t.Context())
	require.NoError(t, err)

	require.NoError(t, w.agent.Providers().DisableManifestFetch(t.Context()))
	off, err := w.agent.Providers().ManifestFetch(t.Context())
	require.NoError(t, err)
	require.NoError(t, w.agent.Providers().EnableManifestFetch(t.Context()))
	on, err := w.agent.Providers().ManifestFetch(t.Context())
	require.NoError(t, err)

	assert.True(t, initial)
	assert.False(t, off)
	assert.True(t, on)
}

func TestProvidersDescriptors_ReportsTheShippedOnesAndRefusesAnUpload(t *testing.T) {
	w := newWorld(t)

	reports, err := w.agent.Providers().Descriptors(t.Context())
	_, uploadErr := w.agent.Providers().UploadDescriptor(t.Context(), []byte("junk"))

	require.NoError(t, err)
	assert.NotEmpty(t, reports)
	require.Error(t, uploadErr)
}

func TestProvidersDefaultPermissionLevel_StartsAtAShippedLevel(t *testing.T) {
	w := newWorld(t)

	got, err := w.agent.Providers().DefaultPermissionLevel(t.Context())

	require.NoError(t, err)
	assert.Contains(t, permission.PermissionLevels(), got)
}

func TestProvidersSetDefaultPermissionLevel_RefusesAnUnknownLevel(t *testing.T) {
	w := newWorld(t)

	err := w.agent.Providers().SetDefaultPermissionLevel(t.Context(), "no-such-level")

	require.Error(t, err)
}

func TestProvidersSlashCatalog_RefusesAnUnknownThread(t *testing.T) {
	w := newWorld(t)

	_, err := w.agent.Providers().SlashCatalog(t.Context(), "nope")

	require.Error(t, err)
}
