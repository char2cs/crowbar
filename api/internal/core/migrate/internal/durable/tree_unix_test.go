//go:build linux

package durable_test

import (
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func put(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
}

func TestSyncTree_FlushesAHomeWithEntriesItCannotOpen(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	root := t.TempDir()
	put(t, filepath.Join(root, "state", "store", "a.db"))
	put(t, filepath.Join(root, "projects", "p", "worktree", ".git"))
	put(t, filepath.Join(root, "sealed", "inside"))
	put(t, filepath.Join(root, "unreadable"))
	require.NoError(t, os.Chmod(filepath.Join(root, "unreadable"), 0))
	require.NoError(t, os.Chmod(filepath.Join(root, "sealed"), 0))
	t.Cleanup(func() { require.NoError(t, os.Chmod(filepath.Join(root, "sealed"), 0o700)) })
	require.NoError(t, os.Symlink("nowhere", filepath.Join(root, "dangling")))
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", filepath.Join(root, "s"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, listener.Close()) })

	require.NoError(t, durable.SyncTree(root))
}

func TestSyncTree_AMissingHomeIsAnError(t *testing.T) {
	require.ErrorIs(t, durable.SyncTree(filepath.Join(t.TempDir(), "gone")), fs.ErrNotExist)
}

func TestSyncTree_LeavesTheProcessLocksOfOpenDatabases(t *testing.T) {
	root := t.TempDir()
	database := filepath.Join(root, "view.db")
	for _, path := range []string{database, database + "-wal", database + "-shm"} {
		put(t, path)
	}
	held := []*os.File{lockedFile(t, database), lockedFile(t, database+"-shm")}

	require.NoError(t, durable.SyncTree(root))

	for _, file := range held {
		assert.True(t, processLockHeld(t, file.Name()), file.Name())
	}
}

func lockedFile(
	t *testing.T,
	path string,
) *os.File {
	t.Helper()
	file, err := os.OpenFile(filepath.Clean(path), os.O_RDWR, 0o600)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, file.Close()) })
	lock := unix.Flock_t{Type: unix.F_WRLCK, Whence: io.SeekStart}
	require.NoError(t, unix.FcntlFlock(file.Fd(), unix.F_SETLK, &lock))
	return file
}

func processLockHeld(
	t *testing.T,
	path string,
) bool {
	t.Helper()
	probe, err := os.OpenFile(filepath.Clean(path), os.O_RDWR, 0o600)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, probe.Close()) })
	lock := unix.Flock_t{Type: unix.F_WRLCK, Whence: io.SeekStart}
	require.NoError(t, unix.FcntlFlock(probe.Fd(), unix.F_OFD_GETLK, &lock))
	return lock.Type != unix.F_UNLCK
}
