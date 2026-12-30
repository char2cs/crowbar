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

func TestNew_WithATreeAndAnchorsTellsBoth(t *testing.T) {
	base := t.TempDir()
	resolved, err := filepath.EvalSymlinks(base)
	require.NoError(t, err)
	root := filepath.Join(resolved, "root")
	require.NoError(t, os.Mkdir(root, 0o700))
	be, err := backend.New(t.Context(), stream.Spec{
		Tree:    root,
		Anchors: []string{root},
		Skip:    func(string) bool { return false },
	})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, be.Close()) })
	written := filepath.Join(root, "a.txt")

	require.NoError(t, os.WriteFile(written, nil, 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(resolved, "beside"), 0o700))

	seen := map[string]bool{}
	for !seen[written] || !seen[root] {
		seen[(<-be.Events()).Name] = true
	}
}
