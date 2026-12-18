package slowfs_test

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

const scratchMode = 0o600

func writeAfterOpen(
	t *testing.T,
	flags int,
) (
	before int64,
	after int64,
	backing string,
) {
	t.Helper()
	backing = t.TempDir()
	if flags&os.O_CREATE == 0 {
		require.NoError(t, os.WriteFile(filepath.Join(backing, "out.txt"), nil, scratchMode))
	}
	var paused atomic.Int64
	dir := mountSlow(t, backing, &paused)
	file, err := os.OpenFile(filepath.Join(dir, "out.txt"), flags, scratchMode)
	require.NoError(t, err)
	before = paused.Load()
	_, err = file.Write([]byte("data"))
	require.NoError(t, err)
	require.NoError(t, file.Close())
	return before, paused.Load(), backing
}

func TestDelayedFilePausesWrite(t *testing.T) {
	tests := []struct {
		name  string
		flags int
	}{
		{name: "opened file", flags: os.O_WRONLY},
		{name: "created file", flags: os.O_WRONLY | os.O_CREATE},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, after, backing := writeAfterOpen(t, tt.flags)

			require.Greater(t, after, before)
			written, err := os.ReadFile(filepath.Join(backing, "out.txt"))
			require.NoError(t, err)
			require.Equal(t, "data", string(written))
		})
	}
}
