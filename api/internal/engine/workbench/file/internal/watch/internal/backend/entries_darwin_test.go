//go:build darwin && cgo

package backend_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

const entryRounds = 100

func TestNew_WithoutATreeTellsEveryChangeOfAName(t *testing.T) {
	entry := filepath.Join(t.TempDir(), "entry")
	be, err := backend.New(t.Context(), stream.Spec{Anchors: []string{entry}})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, be.Close()) })

	for range entryRounds {
		require.NoError(t, os.Mkdir(entry, 0o700))
		assert.Equal(t, stream.Event{Name: entry}, <-be.Events())
		require.NoError(t, os.Remove(entry))
		assert.Equal(t, stream.Event{Name: entry}, <-be.Events())
	}
}

func TestNew_WithoutATreeTellsWhenAPermissionOnAHeldFolderChanges(t *testing.T) {
	folder := t.TempDir()
	entry := filepath.Join(folder, "entry")
	be, err := backend.New(t.Context(), stream.Spec{Anchors: []string{entry}})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, be.Close()) })

	require.NoError(t, os.Chmod(folder, 0o711))

	assert.Equal(t, stream.Event{Name: entry}, <-be.Events())
}
