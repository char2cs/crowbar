//go:build !darwin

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

func TestNew_WatchesAFileOrATree(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "doc.md")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	tests := []struct {
		name string
		spec stream.Spec
	}{
		{name: "file", spec: stream.Spec{Tree: file, File: true}},
		{name: "tree", spec: stream.Spec{Tree: dir, Skip: func(string) bool { return false }}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			be, err := backend.New(t.Context(), tt.spec)

			require.NoError(t, err)
			assert.NoError(t, be.Close())
		})
	}
}
