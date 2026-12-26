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
