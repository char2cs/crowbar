package choice_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/toolswitch"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type memoryStore[T any] struct {
	rows    map[string]T
	keyOf   func(T) string
	failing error
}

func newMemoryStore[T any](
	keyOf func(T) string,
) *memoryStore[T] {
	return &memoryStore[T]{rows: map[string]T{}, keyOf: keyOf}
}

func (m *memoryStore[T]) FindByKey(
	_ context.Context,
	id string,
) (
	found *T,
	err error,
) {
	row, ok := m.rows[id]
	if ok {
		found = &row
	}
	return found, m.failing
}

func (m *memoryStore[T]) Save(
	_ context.Context,
	item T,
) error {
	m.rows[m.keyOf(item)] = item
	return m.failing
}

func (m *memoryStore[T]) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.rows, id)
	return m.failing
}

func (m *memoryStore[T]) FindAll(
	_ context.Context,
) (
	all []T,
	err error,
) {
	for _, row := range m.rows {
		all = append(all, row)
	}
	return all, m.failing
}

func newPreferences(
	stored ...domain.AgentProviderPreference,
) *memoryStore[domain.AgentProviderPreference] {
	store := newMemoryStore(func(p domain.AgentProviderPreference) string { return p.ProviderID })
	for _, pref := range stored {
		store.rows[pref.ProviderID] = pref
	}
	return store
}

type staticCatalog []domain.AgentProvider

func (s staticCatalog) Providers(
	context.Context,
) (
	[]domain.AgentProvider,
	error,
) {
	return s, nil
}

type staticGate map[string]error

func (s staticGate) Blocked(
	context.Context,
) (
	map[string]error,
	error,
) {
	return s, nil
}

func threeProviders() staticCatalog {
	return staticCatalog{
		{ID: "gamma", Connected: true},
		{ID: "alpha", Connected: true},
		{ID: "beta"},
	}
}

func idsOf(providers []domain.AgentProvider) (ids []string) {
	for _, p := range providers {
		ids = append(ids, p.ID)
	}
	return ids
}

func storedIDs(
	t *testing.T,
	store *memoryStore[domain.AgentProviderPreference],
) (ids []string) {
	t.Helper()
	all, err := store.FindAll(t.Context())
	require.NoError(t, err)
	for _, pref := range all {
		ids = append(ids, pref.ProviderID)
	}
	slices.Sort(ids)
	return ids
}

func codeOf(err error) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}

func TestChoicesList(t *testing.T) {
	tests := []struct {
		name    string
		stored  []domain.AgentProviderPreference
		gate    staticGate
		wantIDs []string
	}{
		{
			name:    "unstored providers sort by id",
			wantIDs: []string{"alpha", "beta", "gamma"},
		},
		{
			name: "stored providers come first by priority",
			stored: []domain.AgentProviderPreference{
				{ProviderID: "gamma", Priority: 0},
				{ProviderID: "beta", Priority: 1},
			},
			wantIDs: []string{"gamma", "beta", "alpha"},
		},
		{
			name:    "blocked descriptors are left out",
			gate:    staticGate{"beta": errors.New("broken")},
			wantIDs: []string{"alpha", "gamma"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(newPreferences(tt.stored...), threeProviders(), tt.gate)

			got, err := choices.List(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantIDs, idsOf(got))
		})
	}
}

func TestChoicesList_AppliesTheStoredSwitches(t *testing.T) {
	tests := []struct {
		name        string
		stored      []domain.AgentProviderPreference
		wantEnabled bool
		wantMCP     bool
	}{
		{name: "unset means on", wantEnabled: true, wantMCP: true},
		{name: "disabled", stored: []domain.AgentProviderPreference{{ProviderID: "alpha", Disabled: true}}, wantMCP: true},
		{name: "tools off", stored: []domain.AgentProviderPreference{{ProviderID: "alpha", MCPDisabled: true}}, wantEnabled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			catalog := staticCatalog{{ID: "alpha", Connected: true}}

			got, err := newChoices(newPreferences(tt.stored...), catalog, staticGate{}).List(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.wantEnabled, got[0].Enabled)
			require.Equal(t, tt.wantMCP, got[0].MCPEnabled)
		})
	}
}

func TestChoicesDefault(t *testing.T) {
	tests := []struct {
		name   string
		stored []domain.AgentProviderPreference
		want   string
	}{
		{name: "first enabled and installed", want: "alpha"},
		{
			name:   "skips disabled",
			stored: []domain.AgentProviderPreference{{ProviderID: "alpha", Disabled: true}},
			want:   "gamma",
		},
		{
			name: "none usable",
			stored: []domain.AgentProviderPreference{
				{ProviderID: "alpha", Disabled: true},
				{ProviderID: "gamma", Disabled: true},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(newPreferences(tt.stored...), threeProviders(), staticGate{})

			got, err := choices.Default(t.Context())

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestChoicesRequireEnabled(t *testing.T) {
	tests := []struct {
		name    string
		stored  []domain.AgentProviderPreference
		gate    staticGate
		wantErr error
	}{
		{name: "enabled"},
		{
			name:    "disabled by the user",
			stored:  []domain.AgentProviderPreference{{ProviderID: "alpha", Disabled: true}},
			wantErr: registry.ErrDisabled,
		},
		{
			name:    "blocked descriptor",
			gate:    staticGate{"alpha": registry.ErrBlocked},
			wantErr: registry.ErrBlocked,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(newPreferences(tt.stored...), staticCatalog{}, tt.gate)

			err := choices.RequireEnabled(t.Context(), "alpha")

			require.Equal(t, tt.wantErr == nil, err == nil)
			require.True(t, tt.wantErr == nil || errors.Is(err, tt.wantErr))
		})
	}
}

func TestChoicesMCPEnabled(t *testing.T) {
	tests := []struct {
		name   string
		stored []domain.AgentProviderPreference
		want   bool
	}{
		{name: "unset means on", want: true},
		{
			name:   "switched off",
			stored: []domain.AgentProviderPreference{{ProviderID: "alpha", MCPDisabled: true}},
		},
		{
			name:   "stored on",
			stored: []domain.AgentProviderPreference{{ProviderID: "alpha"}},
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			choices := newChoices(newPreferences(tt.stored...), staticCatalog{}, staticGate{})

			got, err := choices.MCPEnabled(t.Context(), "alpha")

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestChoicesReplace(t *testing.T) {
	tests := []struct {
		name     string
		existing []domain.AgentProviderPreference
		submit   []domain.AgentProviderPreference
		want     []string
		wantCode problem.Code
	}{
		{
			name:     "replaces the stored set",
			existing: []domain.AgentProviderPreference{{ProviderID: "alpha"}, {ProviderID: "beta"}},
			submit:   []domain.AgentProviderPreference{{ProviderID: "beta", Disabled: true}, {ProviderID: "gamma"}},
			want:     []string{"beta", "gamma"},
		},
		{
			name:     "unknown provider is rejected and nothing changes",
			existing: []domain.AgentProviderPreference{{ProviderID: "alpha"}},
			submit:   []domain.AgentProviderPreference{{ProviderID: "nope"}},
			want:     []string{"alpha"},
			wantCode: problem.InvalidArgument,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefs := newPreferences(tt.existing...)

			err := newChoices(prefs, threeProviders(), staticGate{}).Replace(t.Context(), tt.submit)

			require.Equal(t, tt.wantCode, codeOf(err))
			require.Equal(t, tt.want, storedIDs(t, prefs))
		})
	}
}

func TestChoices_StoreFailuresAreWrapped(t *testing.T) {
	boom := errors.New("boom")
	prefs := newPreferences()
	prefs.failing = boom
	choices := newChoices(prefs, threeProviders(), staticGate{})

	_, listErr := choices.List(t.Context())
	_, defaultErr := choices.Default(t.Context())
	requireErr := choices.RequireEnabled(t.Context(), "alpha")
	_, mcpErr := choices.MCPEnabled(t.Context(), "alpha")
	replaceErr := choices.Replace(t.Context(), nil)

	for _, err := range []error{listErr, defaultErr, requireErr, mcpErr, replaceErr} {
		require.ErrorIs(t, err, boom)
	}
}

func newChoices(
	prefs *memoryStore[domain.AgentProviderPreference],
	catalog choice.Catalog,
	gate registry.Gate,
) *choice.Choices {
	return choice.NewChoices(prefs, catalog, gate, toolswitch.NewToolSwitch(prefs))
}
