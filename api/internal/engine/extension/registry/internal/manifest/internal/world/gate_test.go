package world_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

func TestGate(t *testing.T) {
	tests := []struct {
		name  string
		data  string
		newer bool
		key   string
	}{
		{"the supported manifest and world", "manifest: 1\nworld: crowbar:extension/extension@1.0.0\n", false, ""},
		{"an older world", "manifest: 1\nworld: crowbar:extension/extension@0.9.0\n", false, ""},
		{"a newer manifest schema", "manifest: 2\n", true, "manifest"},
		{"a newer world", "manifest: 1\nworld: crowbar:extension/extension@1.1.0\n", true, "world"},
		{"an unparsable world is left to later checks", "manifest: 1\nworld: x\n", false, ""},
		{"a document that is not yaml mapping", "manifest: [", false, "document"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := world.Gate([]byte(tt.data))

			if tt.key == "" {
				require.NoError(t, err)
				return
			}
			if tt.newer {
				var newer world.NeedsNewer
				require.ErrorAs(t, err, &newer)
				assert.Equal(t, tt.key, newer.Key)
				return
			}
			var bad refuse.BadPackage
			require.True(t, errors.As(err, &bad))
			assert.Contains(t, bad.Key, tt.key)
		})
	}
}
