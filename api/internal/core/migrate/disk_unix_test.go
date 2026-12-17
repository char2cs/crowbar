//go:build !windows && !linux

package migrate

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFreeBytes_ReportsTheVolumeOfAnExistingPath(t *testing.T) {
	got, err := freeBytes(t.TempDir())

	require.NoError(t, err)
	assert.Positive(t, got)
}

func TestFreeBytes_FailsForAPathThatDoesNotExist(t *testing.T) {
	_, err := freeBytes(filepath.Join(t.TempDir(), "missing"))

	require.ErrorContains(t, err, "migrate: free space of")
}
