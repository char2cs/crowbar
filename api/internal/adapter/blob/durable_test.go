package blob_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func isTempFile(
	path string,
	info os.FileInfo,
) bool {
	return !info.IsDir() && strings.HasPrefix(filepath.Base(path), ".tmp-")
}

func TestPut_LeavesNoTemporaryFilesBehind(t *testing.T) {
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)

	_, err = s.Put([]byte("payload"))
	require.NoError(t, err)

	var temps []string
	require.NoError(t, filepath.Walk(root, func(
		p string,
		info os.FileInfo,
		err error,
	) error {
		if err == nil && isTempFile(p, info) {
			temps = append(temps, p)
		}
		return nil
	}))
	assert.Empty(t, temps, "the write is temp-then-rename; the temp must not survive")
}

func TestPut_StoresPayloadsReadableOnlyByTheDaemon(t *testing.T) {
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)

	ref, err := s.Put([]byte("private tool output"))
	require.NoError(t, err)

	digest := strings.TrimPrefix(ref, blob.RefPrefix)
	info, statErr := os.Stat(filepath.Join(root, digest[:2], digest[2:4], digest))
	require.NoError(t, statErr)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestPut_ReportsAFailureToWrite(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	root := filepath.Join(t.TempDir(), "content")
	s, err := blob.Open(root)
	require.NoError(t, err)
	require.NoError(t, os.Chmod(root, 0o500))
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) })

	_, err = s.Put([]byte("payload"))

	assert.Error(t, err)
}
