package hometree

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fill(
	t *testing.T,
	dir string,
) {
	t.Helper()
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
}

func TestScan_CountsFilesAndBytesAndSkipsTheHomeLock(t *testing.T) {
	dir := t.TempDir()
	fill(t, dir)

	got, err := Scan(dir)

	require.NoError(t, err)
	assert.Equal(t, int64(3+5+7), got.Bytes)
	assert.Equal(t, 4, got.Files)
	assert.NoError(t, got.Unsupported)
}

func TestScan_AMissingDirectoryIsEmpty(t *testing.T) {
	got, err := Scan(filepath.Join(t.TempDir(), "missing"))

	require.NoError(t, err)
	assert.Zero(t, got)
}

func TestScan_RecordsTheFirstUnsupportedEntry(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a"), []byte("a"), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(dir, "a"), filepath.Join(dir, "b-link")))

	got, err := Scan(dir)

	require.NoError(t, err)
	require.ErrorContains(t, got.Unsupported, "symlink")
	assert.Equal(t, 1, got.Files)
}

func TestSize(t *testing.T) {
	dir := t.TempDir()
	fill(t, dir)

	assert.Equal(t, int64(15), Size(dir))
	assert.Zero(t, Size(filepath.Join(dir, "missing")))
}
