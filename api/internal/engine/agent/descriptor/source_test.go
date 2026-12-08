package descriptor_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestRegistrySourceFor(t *testing.T) {
	home := t.TempDir()
	writeOverride(t, home, "claude", "id: claude\n")
	tests := []struct {
		name     string
		id       string
		found    bool
		wantPath string
	}{
		{"override wins", "claude", true, filepath.Join(home, "descriptors", "claude.yaml")},
		{"embedded when no override", "codex", true, ""},
		{"unknown id", "nope", false, ""},
		{"unsafe id", "../claude", false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source, ok := descriptor.New(home).SourceFor(home, tc.id)
			require.Equal(t, tc.found, ok)
			require.Equal(t, tc.wantPath, source.Path)
		})
	}
}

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
	sources, err := descriptor.New(home).Sources(home)
	require.NoError(t, err)
	ids := make([]string, 0, len(sources))
	for _, source := range sources {
		ids = append(ids, source.ID)
	}
	require.Equal(t, []string{"claude", "codex", "custom", "hermes"}, ids)
	require.NotEmpty(t, sources[0].Path)
	require.Empty(t, sources[1].Path)
}
