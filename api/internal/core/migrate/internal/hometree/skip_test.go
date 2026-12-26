package hometree

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func entriesOf(
	t *testing.T,
	dir string,
) (
	out map[string]fs.DirEntry,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	out = map[string]fs.DirEntry{}
	for _, entry := range entries {
		out[entry.Name()] = entry
	}
	return out
}

func TestIsHomeLock(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, ".lock"), nil, 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(root, "sub"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(root, "sub", ".lock"), nil, 0o600))
	entries := entriesOf(t, root)

	assert.True(t, IsHomeLock(root, filepath.Join(root, ".lock"), entries[".lock"]))
	assert.False(t, IsHomeLock(root, filepath.Join(root, "sub", ".lock"), entriesOf(t, filepath.Join(root, "sub"))[".lock"]))
	assert.False(t, IsHomeLock(root, filepath.Join(root, "sub"), entries["sub"]))
}

func TestNoSkip(t *testing.T) {
	assert.False(t, NoSkip("", "", nil))
}
