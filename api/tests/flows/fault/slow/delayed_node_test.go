package slow_test

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"

	"github.com/stretchr/testify/require"
)

func TestDelayedNodePausesLookupAndRead(t *testing.T) {
	backing := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(backing, "note.txt"), []byte("hello"), testkit.ScratchMode))
	var paused atomic.Int64
	dir := mountSlow(t, backing, &paused)

	content, err := os.ReadFile(filepath.Join(dir, "note.txt"))

	require.NoError(t, err)
	require.Equal(t, "hello", string(content))
	require.Positive(t, paused.Load())
}
