//go:build !windows && !linux

package disk

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFreeBytes_ReportsTheVolumeOfAnExistingPath(t *testing.T) {
	got, err := FreeBytes(t.TempDir())

	require.NoError(t, err)
	assert.Positive(t, got)
}

func TestFreeBytes_FailsForAPathThatDoesNotExist(t *testing.T) {
	_, err := FreeBytes(filepath.Join(t.TempDir(), "missing"))

	require.ErrorContains(t, err, "migrate: free space of")
}
