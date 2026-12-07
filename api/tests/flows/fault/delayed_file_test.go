package fault_test

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSlowFSDelaysWrite(t *testing.T) {
	backing := t.TempDir()
	var paused atomic.Int64
	dir := mountSlow(t, backing, &paused)

	require.NoError(t, os.WriteFile(filepath.Join(dir, "out.txt"), []byte("data"), scratchMode))

	written, err := os.ReadFile(filepath.Join(backing, "out.txt"))
	require.NoError(t, err)
	require.Equal(t, "data", string(written))
	require.Positive(t, paused.Load())
}
