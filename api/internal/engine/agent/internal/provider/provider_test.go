package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ choice.Catalog = provider.Offers(nil)

func TestNewToolSwitchReadsStoredPreferences(t *testing.T) {
	tests := []struct {
		name   string
		stored []agent.ProviderPreference
		want   bool
	}{
		{name: "unset means on", want: true},
		{name: "switched off", stored: []agent.ProviderPreference{{ProviderID: "alpha", MCPDisabled: true}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := provider.NewToolSwitch(memory.NewProviderPreferences(tc.stored...)).MCPEnabled(t.Context(), "alpha")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestNewLevelDefaultsToFullAuto(t *testing.T) {
	store := memory.NewStore(func(p permission.PermissionDefault) string { return p.ID })

	got, err := provider.NewLevel(store).Get(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "full-auto", got)
}

func TestConstructorsBuild(t *testing.T) {
	tools := provider.NewToolSwitch(memory.NewProviderPreferences())
	tests := []struct {
		name string
		got  any
	}{
		{"choices", provider.NewChoices(memory.NewProviderPreferences(), nil, provider.NewDescriptors(descriptor.New(t.TempDir())), tools)},
		{"descriptors", provider.NewDescriptors(descriptor.New(t.TempDir()))},
		{"offers", provider.NewOffers(nil, nil, nil, nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotNil(t, tc.got)
		})
	}
}
