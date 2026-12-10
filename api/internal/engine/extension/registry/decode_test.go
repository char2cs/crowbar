package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestDecodeReadsTheUnpackSpec(t *testing.T) {
	spec, err := registry.Decode(gitManifest(t, "1.0.0", func(text string) string { return text }))

	require.NoError(t, err)
	assert.Equal(t, "git", spec.ID)
	assert.Equal(t, "1.0.0", spec.Version)
	assert.Equal(t, "extension.wasm", spec.Wasm)
	assert.Contains(t, spec.Files, "ui/index.html")
}

func TestDecodeRefusesABadManifest(t *testing.T) {
	_, err := registry.Decode([]byte("manifest: 1\n"))

	require.Error(t, err)
}
