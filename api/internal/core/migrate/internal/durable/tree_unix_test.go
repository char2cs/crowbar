//go:build linux

package durable_test

import (
	"encoding/binary"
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

func TestSyncTree_FlushesEveryEntryButCheckoutsAndOpenDatabases(t *testing.T) {
	root := t.TempDir()
	flushed := []string{"state/store/closed.db", "state/store/open.db-wal", "chats/t/attachments/a.png"}
	left := []string{"state/store/open.db", "state/store/open.db-shm", "projects/p/worktree/main.go"}
	for _, path := range append(append([]string{"projects/p/worktree/.git"}, flushed...), left...) {
		put(t, filepath.Join(root, path))
	}
	opened := watchOpens(t, root, append(flushed, left...))

	require.NoError(t, durable.SyncTree(root))

	assert.ElementsMatch(t, flushed, opened())
}

func watchOpens(
	t *testing.T,
	root string,
	paths []string,
) func() []string {
	t.Helper()
	queue, err := unix.InotifyInit1(unix.IN_NONBLOCK)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, unix.Close(queue)) })
	watched := map[int32]string{}
	for _, path := range paths {
		id, err := unix.InotifyAddWatch(queue, filepath.Join(root, path), unix.IN_OPEN)
		require.NoError(t, err)
		watched[int32(id)] = path
	}
	return func() (opened []string) {
		events := make([]byte, 64*unix.SizeofInotifyEvent)
		read, err := unix.Read(queue, events)
		require.NoError(t, err)
		for at := 0; at < read; at += unix.SizeofInotifyEvent {
			opened = append(opened, watched[int32(binary.NativeEndian.Uint32(events[at:]))])
		}
		return opened
	}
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
