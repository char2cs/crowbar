package sqlite_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	synchronousNormal = 1
	readPoolSize      = 4
)

func assertSynchronousNormal(
	t *testing.T,
	db *gorm.DB,
	n int,
) {
	t.Helper()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	ctx := context.Background()
	for i := range n {
		conn, err := sqlDB.Conn(ctx)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, conn.Close()) })
		var mode int
		require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&mode))
		assert.Equal(t, synchronousNormal, mode, "connection %d must run synchronous=NORMAL", i)
	}
}

func TestOpenReadPoolDB_EveryConnectionIsSynchronousNormal(t *testing.T) {
	db, err := sqlite.OpenReadPoolDB(filepath.Join(t.TempDir(), "pool.db"))
	require.NoError(t, err)
	assertSynchronousNormal(t, db, readPoolSize)
}

func TestOpenDB_IsSynchronousNormal(t *testing.T) {
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "single.db"))
	require.NoError(t, err)
	assertSynchronousNormal(t, db, 1)
}

func TestOpenDB_StillSingleConnection(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	assert.Equal(t, 1, sqlDB.Stats().MaxOpenConnections)
}

func TestOpenReadPoolDB_HasReadPoolConnections(t *testing.T) {
	db, err := sqlite.OpenReadPoolDB(filepath.Join(t.TempDir(), "pool.db"))
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	assert.Equal(t, readPoolSize, sqlDB.Stats().MaxOpenConnections)
}

func TestOpenDB_ReadonlyDB_FailsToOpen(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "ro.db")

	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	require.NoError(t, os.Chmod(path, 0o444))
	require.NoError(t, os.Chmod(dir, 0o555))
	t.Cleanup(func() {
		require.NoError(t, os.Chmod(dir, 0o755))
		require.NoError(t, os.Chmod(path, 0o644))
	})

	_, err = sqlite.OpenDB(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "readonly database")
}

func TestOpenReadPoolDB_KeepsEveryConnectionItOpened(t *testing.T) {
	db, err := sqlite.OpenReadPoolDB(filepath.Join(t.TempDir(), "pool.db"))
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })

	var held []*sql.Conn
	for range readPoolSize {
		conn, err := pool.Conn(context.Background())
		require.NoError(t, err)
		held = append(held, conn)
	}
	for _, conn := range held {
		require.NoError(t, conn.Close())
	}

	assert.Zero(t, pool.Stats().MaxIdleClosed)
}
