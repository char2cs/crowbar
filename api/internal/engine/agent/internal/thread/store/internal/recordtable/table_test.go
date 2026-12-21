package recordtable_test

import (
	"database/sql"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/recordtable"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func openDB(
	t *testing.T,
) *sql.DB {
	t.Helper()
	gormDB, err := sqlite.OpenDB(t.TempDir() + "/agent.db")
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func openRows(
	t *testing.T,
) (
	recordtable.Records,
	*sql.DB,
) {
	t.Helper()
	db := openDB(t)
	rows, err := recordtable.Open(t.Context(), db)
	require.NoError(t, err)
	return rows, db
}

func TestOpen_CreatesTheTablesOnceAndTwice(t *testing.T) {
	db := openDB(t)

	_, firstErr := recordtable.Open(t.Context(), db)
	rows, secondErr := recordtable.Open(t.Context(), db)
	empty, emptyErr := rows.Empty(t.Context())

	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	require.NoError(t, emptyErr)
	assert.True(t, empty)
}
