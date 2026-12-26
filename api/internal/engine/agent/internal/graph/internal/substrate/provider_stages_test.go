package substrate_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/substrate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

const claude = "claude"

type memory[T any] struct {
	rows map[string]T
	key  func(T) string
}

func newMemory[T any](
	key func(T) string,
) *memory[T] {
	return &memory[T]{rows: map[string]T{}, key: key}
}

func (m *memory[T]) FindByKey(
	_ context.Context,
	id string,
) (
	*T,
	error,
) {
	row, ok := m.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (m *memory[T]) Save(
	_ context.Context,
	item T,
) error {
	m.rows[m.key(item)] = item
	return nil
}

func (m *memory[T]) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.rows, id)
	return nil
}

func (m *memory[T]) FindAll(
	_ context.Context,
) (
	rows []T,
	err error,
) {
	for _, row := range m.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

type offline struct{}

func (offline) RoundTrip(
	*http.Request,
) (
	*http.Response,
	error,
) {
	return nil, errors.New("offline")
}

func grant(
	context.Context,
) (
	func(),
	error,
) {
	return func() {}, nil
}

func refuse(
	context.Context,
	*descriptor.Descriptor,
	spawn.ProbeEndpoint,
	string,
	map[string]any,
) (
	[]byte,
	error,
) {
	return nil, errors.New("offline")
}

type shellPath struct{}

func (shellPath) Resolve(
	string,
) string {
	return "/bin/sh"
}

type providerWorld struct {
	stages      substrate.ProviderStages
	defaults    *memory[setting.PermissionDefault]
	preferences *memory[domainagent.ProviderPreference]
}

func newDiscovery(
	t *testing.T,
	registry descriptor.Registry,
) substrate.DiscoveryStages {
	t.Helper()
	fetched := newMemory(func(f domainagent.ModelManifestFetch) string { return "" })
	probes := spawn.NewProbeExecutor(shellPath{}, grant, refuse)
	return substrate.NewDiscoveryStages(fetched, &http.Client{Transport: offline{}}, t.TempDir(), probes, registry.ModelManifest())
}

func newProviderWorld(
	t *testing.T,
) (
	w providerWorld,
) {
	t.Helper()
	registry := descriptor.New(t.TempDir())
	w = providerWorld{
		defaults:    newMemory(func(d setting.PermissionDefault) string { return d.ID }),
		preferences: newMemory(func(p domainagent.ProviderPreference) string { return p.ProviderID }),
	}
	w.stages = substrate.NewProviderStages(
		w.defaults, w.preferences, shellPath{}, registry, newDiscovery(t, registry).Inventory, provider.NewToolSwitch(w.preferences),
	)
	return w
}

func TestProviderStages_ChoicesListTheEmbeddedProvidersThePreferencesAllow(t *testing.T) {
	w := newProviderWorld(t)

	listed, err := w.stages.Choices.List(t.Context())
	require.NoError(t, err)
	ids := make([]string, 0, len(listed))
	for _, p := range listed {
		ids = append(ids, p.ID)
		assert.True(t, p.Connected, p.ID)
	}
	require.Contains(t, ids, claude)

	require.NoError(t, w.preferences.Save(t.Context(), domainagent.ProviderPreference{ProviderID: claude, Disabled: true}))
	require.Error(t, w.stages.Choices.RequireEnabled(t.Context(), claude))
	blocked, err := w.stages.Gate.Blocked(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, blocked, claude)
}

func TestProviderStages_DefaultPermissionLevelRoundTripsThroughItsStore(t *testing.T) {
	w := newProviderWorld(t)

	require.NoError(t, w.stages.Defaults.Set(t.Context(), setting.PermissionLevels()[0]))

	got, err := w.stages.Defaults.Get(t.Context())
	require.NoError(t, err)
	assert.Equal(t, setting.PermissionLevels()[0], got)
	assert.Equal(t, setting.PermissionLevels()[0], w.defaults.rows[setting.PermissionDefaultLevelKey].Level)
}

func TestProviderStages_OffersListTheProvidersOfTheHome(t *testing.T) {
	offered, err := newProviderWorld(t).stages.Offers.Providers(t.Context())

	require.NoError(t, err)
	assert.NotEmpty(t, offered)
}

func TestProviderStages_OffersListTheModelsAndEffortsOfAManifestProvider(t *testing.T) {
	offered, err := newProviderWorld(t).stages.Offers.Providers(t.Context())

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
