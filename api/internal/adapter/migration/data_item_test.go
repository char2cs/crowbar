package migration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDataItem_Key(t *testing.T) {
	assert.Equal(t, "threads/c1", dataItem{thread: "c1"}.key())
}

func TestDataItem_RemoveOriginals(t *testing.T) {
	root := t.TempDir()
	moved, kept := filepath.Join(root, "relay"), filepath.Join(root, "attachments")
	writeTree(t, moved, map[string]string{"r": "r"})
	writeTree(t, kept, map[string]string{"a": "a"})
	item := dataItem{thread: "c1", sources: []dataSource{{from: moved}, {from: kept, kept: true}}}

	require.NoError(t, item.removeOriginals())

	assert.NoDirExists(t, moved)
	assert.DirExists(t, kept)
	require.NoError(t, item.removeOriginals(), "removing twice is not an error")
}
