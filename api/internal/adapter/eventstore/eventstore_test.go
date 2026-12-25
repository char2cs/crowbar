package eventstore

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	synchronousNormal = 1
	ownerOnlyMode     = os.FileMode(0o600)
)

func TestNewEventStore_InvalidPath_ReturnsError(t *testing.T) {
	_, err := NewEventStore("/nonexistent-dir-crowbar/db.sqlite")
	assert.Error(t, err)
}

func TestNewEventStore_ReadonlyDB_FailsToOpen(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "ro.sqlite")

	s, err := NewEventStore(path)
	require.NoError(t, err)
	closer, ok := s.(interface{ Close() error })
	require.True(t, ok)
	require.NoError(t, closer.Close())

	require.NoError(t, os.Chmod(path, 0o444))
	require.NoError(t, os.Chmod(dir, 0o555))
	t.Cleanup(func() {
		require.NoError(t, os.Chmod(dir, 0o755))
		require.NoError(t, os.Chmod(path, 0o644))
	})

	_, err = NewEventStore(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "readonly database")
}

func TestNewEventStore_IsSynchronousNormal(t *testing.T) {
	es := openTemp(t)
	var mode int
	require.NoError(t, es.db.QueryRowContext(context.Background(), "PRAGMA synchronous").Scan(&mode))
	assert.Equal(t, synchronousNormal, mode)
}

func TestNewEventStore_FilesAreOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	events := filepath.Join(dir, "events.db")
	snaps := filepath.Join(dir, "snapshots.db")
	openAt(t, events)
	_, err := NewSnapshotStore(snaps)
	require.NoError(t, err)
	for _, path := range []string{events, snaps} {
		for _, p := range []string{path, path + "-wal", path + "-shm"} {
			info, err := os.Stat(p)
			require.NoError(t, err)
			assert.Equal(t, ownerOnlyMode, info.Mode().Perm(), p)
		}
	}
}

func TestNewEventStore_KeepsEveryConnectionItOpened(t *testing.T) {
	es := openTemp(t)

	var held []*sql.Conn
	for range es.db.Stats().MaxOpenConnections {
		conn, err := es.db.Conn(context.Background())
		require.NoError(t, err)
		held = append(held, conn)
	}
	for _, conn := range held {
		require.NoError(t, conn.Close())
	}

	assert.Zero(t, es.db.Stats().MaxIdleClosed)
}
