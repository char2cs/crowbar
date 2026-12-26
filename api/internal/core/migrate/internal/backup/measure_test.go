package backup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMeasureState_CountsFilesAndBytesAndSkipsTheLock(t *testing.T) {
	dir := t.TempDir()
	for rel, content := range map[string]string{
		"a":           "abc",
		"sub/b":       "12345",
		".lock":       string(make([]byte, 100)),
		"sub/.lock":   "1234567",
		"sub/deep/.x": "",
	} {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
	require.NoError(t, os.Mkdir(filepath.Join(dir, "empty"), 0o700))

	got, err := measureState(dir)

	require.NoError(t, err)
	assert.Equal(t, int64(3+5+7), got.Bytes)
	assert.Equal(t, 4, got.Files, "a file of no bytes is still a file")

	missing, err := measureState(filepath.Join(dir, "missing"))

	require.NoError(t, err)
	assert.Zero(t, missing)
}
