//go:build !windows

package migrate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLockFile_RefusesASecondHolderUntilTheFirstUnlocks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	first, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, first.Close()) })
	second, err := os.OpenFile(path, os.O_RDWR, 0o600)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, second.Close()) })

	require.NoError(t, lockFile(first))
	require.ErrorIs(t, lockFile(second), ErrHomeLocked)

	require.NoError(t, unlockFile(first))
	require.NoError(t, lockFile(second))
}
