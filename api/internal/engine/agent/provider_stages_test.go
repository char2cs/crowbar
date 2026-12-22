package agent_test

import (
	"testing"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/permission"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestProviderStages_ChoicesListTheEmbeddedProvidersThePreferencesAllow(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	listed, err := stages.Choices.List(t.Context())
	require.NoError(t, err)
	ids := make([]string, 0, len(listed))
	for _, p := range listed {
		ids = append(ids, p.ID)
		assert.True(t, p.Connected, p.ID)
	}
	require.Contains(t, ids, claude)

	require.NoError(t, w.preferences.Save(t.Context(), domainagent.ProviderPreference{ProviderID: claude, Disabled: true}))
	require.Error(t, stages.Choices.RequireEnabled(t.Context(), claude))
	blocked, err := stages.Gate.Blocked(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, blocked, claude)
}

func TestProviderStages_DefaultPermissionLevelRoundTripsThroughItsStore(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	require.NoError(t, stages.Defaults.Set(t.Context(), permission.PermissionLevels()[0]))

	got, err := stages.Defaults.Get(t.Context())
	require.NoError(t, err)
	assert.Equal(t, permission.PermissionLevels()[0], got)
	assert.Equal(t, permission.PermissionLevels()[0], w.defaults.rows[permission.PermissionDefaultLevelKey].Level)
}

func TestProviderStages_OffersListTheProvidersOfTheHome(t *testing.T) {
	w := newWorld(t)

	offered, err := agent.StagesOf(w.agent).Offers.Providers(t.Context())

	require.NoError(t, err)
	assert.NotEmpty(t, offered)
}

func TestProviderStages_OffersListTheModelsAndEffortsOfAManifestProvider(t *testing.T) {
	w := newWorld(t)

	offered, err := agent.StagesOf(w.agent).Offers.Providers(t.Context())

	require.NoError(t, err)
	var got domainagent.Provider
	for _, p := range offered {
		if p.ID == claude {
			got = p
		}
	}
	assert.Contains(t, got.Models, "sonnet")
	assert.NotEmpty(t, got.Efforts["sonnet"])
}
