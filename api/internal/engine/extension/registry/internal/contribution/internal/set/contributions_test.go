package set_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func gitManifest(t *testing.T) manifest.Manifest {
	t.Helper()
	raw, err := os.ReadFile("../../../manifest/testdata/git.yaml")
	require.NoError(t, err)
	parsed, err := manifest.Parse(raw)
	require.NoError(t, err)
	return parsed
}

func TestFrom(t *testing.T) {
	got := set.From(gitManifest(t))
	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{"carries every declared contribution", func(t *testing.T) {
			t.Helper()
			assert.True(t, got.Folders.Owner)
			assert.Len(t, got.Actions, 9)
			assert.Len(t, got.Modals, 2)
			assert.Len(t, got.Commands, 2)
			assert.Len(t, got.Settings, 2)
			assert.Len(t, got.Tools, 8)
			assert.Equal(t, []string{"new-thread.footer"}, got.Slots)
			assert.Equal(t, []string{"move", "file-write"}, got.Constraints)
			assert.Contains(t, got.Events.Emit, "git.review-changed")
		}},
		{"is valid", func(t *testing.T) {
			t.Helper()
			require.NoError(t, set.Check(got))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
