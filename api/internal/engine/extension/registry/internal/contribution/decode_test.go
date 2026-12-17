package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestDecode(t *testing.T) {
	spec, err := contribution.Decode(manifestWith(t))

	require.NoError(t, err)
	assert.Equal(t, "git", spec.ID)
	assert.Equal(t, "1.0.0", spec.Version)
	assert.Equal(t, "extension.wasm", spec.Wasm)
	assert.Len(t, spec.Files, 12)
}

func TestDecode_RefusesABadManifest(t *testing.T) {
	_, err := contribution.Decode([]byte("manifest: 1\n"))

	require.Error(t, err)
}
