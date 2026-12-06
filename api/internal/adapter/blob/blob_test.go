package blob_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
)

func newStore(t *testing.T) *blob.Store {
	t.Helper()
	s, err := blob.Open(filepath.Join(t.TempDir(), "content"))
	require.NoError(t, err)
	return s
}

func TestOpen_RefusesAnEmptyRootOrAnUncreatableOne(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "blocker")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))

	tests := map[string]string{
		"empty root":        "",
		"root under a file": filepath.Join(blocker, "content"),
	}
	for name, root := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := blob.Open(root)

			assert.Error(t, err)
		})
	}
}

func TestOpen_CreatesTheRootWhenItIsMissing(t *testing.T) {
	root := filepath.Join(t.TempDir(), "content")

	_, err := blob.Open(root)

	require.NoError(t, err)
	info, err := os.Stat(root)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}
