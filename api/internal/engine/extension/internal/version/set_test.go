package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

func TestNewSharesOneDirectoryAcrossItsRoles(t *testing.T) {
	versions := version.New(t.TempDir())

	releaseOf(t, versions, "1.0.0", map[string][]byte{layout.ManifestName: []byte("m")})

	current, err := versions.Catalog.Current("demo")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", current)
	manifest, err := versions.Reader.Manifest("demo")
	require.NoError(t, err)
	assert.Equal(t, "m", string(manifest))
}
