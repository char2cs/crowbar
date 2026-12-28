package registry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestRegistryEmbeddedSource(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", "id: claude\n")
	source, ok := descriptor.New(home).EmbeddedSource("claude")
	require.True(t, ok)
	require.Empty(t, source.Path)
	require.Greater(t, len(source.Raw), len("id: claude\n"))
	_, ok = descriptor.New(home).EmbeddedSource("../claude")
	require.False(t, ok)
	_, ok = descriptor.New(home).EmbeddedSource("custom")
	require.False(t, ok)
}

func TestRegistrySources_SortedWithOverrides(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", "id: claude\n")
	writeOverride(t, home, "custom", "id: custom\n")
	sources, err := descriptor.New(home).Sources()
	require.NoError(t, err)
	ids := make([]string, 0, len(sources))
	for _, source := range sources {
		ids = append(ids, source.ID)
	}
	require.Equal(t, []string{"claude", "codex", "custom", "hermes"}, ids)
	require.NotEmpty(t, sources[0].Path)
	require.Empty(t, sources[1].Path)
}

func TestEmbeddedDescriptors_ShipThreeProviders(t *testing.T) {
	reports, err := descriptor.New("").ValidateAll()
	require.NoError(t, err)
	ids := make([]string, 0, len(reports))
	for _, report := range reports {
		ids = append(ids, report.ID)
	}
	require.Equal(t, []string{"claude", "codex", "hermes"}, ids)
}

func TestRegistryCustom_IsWhatTheUserAddedUnderAnInstallableID(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", renamedClaude(t, "claude"))
	writeOverride(t, home, "mine", renamedClaude(t, "mine"))
	writeOverride(t, home, "broken", malformedOverride)
	writeOverride(t, home, "Odd.Name", renamedClaude(t, "Odd.Name"))
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"added by the user", "mine", true},
		{"added but malformed", "broken", true},
		{"shipped", "codex", false},
		{"shipped with a user override", "claude", false},
		{"an id no upload accepts", "Odd.Name", false},
		{"unknown", "nope", false},
		{"unsafe", "../mine", false},
		{"empty", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, descriptor.New(home).Custom(tc.id))
		})
	}
	require.False(t, descriptor.New("").Custom("mine"))
}
