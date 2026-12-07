package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TestWorld_Supported(t *testing.T) {
	parsed, err := manifest.Parse([]byte(gitManifest(t)))

	require.NoError(t, err)
	assert.Equal(t, manifest.WorldName+"@1.0.0", parsed.World)
	assert.Equal(t, manifest.SupportedManifest, parsed.Manifest)
}
