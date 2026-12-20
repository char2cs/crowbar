package projection_test

import (
	"database/sql"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store/internal/projection"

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
	projection.Rows,
	*sql.DB,
) {
	t.Helper()
	db := openDB(t)
	rows, err := projection.Open(t.Context(), db)
	require.NoError(t, err)
	return rows, db
}

func TestRows_AnUndecodableRowFailsTheRead(t *testing.T) {
	rows, db := openRows(t)
	_, err := db.ExecContext(t.Context(), "INSERT INTO thread_records (id, space_id, data) VALUES ('bad', 's1', 'not json')")
	require.NoError(t, err)

	_, findErr := rows.Find(t.Context(), "bad")
	_, listErr := rows.List(t.Context(), projection.SelectAll)

	require.ErrorContains(t, findErr, "decode")
	require.ErrorContains(t, listErr, "decode")
}

func TestRows_SaveFindListAndRemove(t *testing.T) {
	rows, _ := openRows(t)
	ctx := t.Context()
	for _, row := range []record.Record{{ID: "b", SpaceID: "s2"}, {ID: "a", SpaceID: "s1"}, {ID: "c", SpaceID: "s1"}} {
		require.NoError(t, rows.Put(ctx, row))
	}

	all, err := rows.List(ctx, projection.SelectAll)
	require.NoError(t, err)
	inSpace, spaceErr := rows.List(ctx, projection.SelectSpace, "s1")
	found, findErr := rows.Find(ctx, "b")

	require.NoError(t, spaceErr)
	require.NoError(t, findErr)
	assert.Equal(t, []string{"a", "b", "c"}, idsOf(all))
	assert.Equal(t, []string{"a", "c"}, idsOf(inSpace))
	assert.Equal(t, "s2", found.SpaceID)
}

func TestRows_AMissingRowIsNotFoundAndAnEmptyTableIsEmpty(t *testing.T) {
	rows, _ := openRows(t)

	_, err := rows.Find(t.Context(), "ghost")
	empty, emptyErr := rows.Empty(t.Context())
	deleted, deletedErr := rows.Deleted(t.Context(), "ghost")

	require.ErrorIs(t, err, record.ErrNotFound)
	require.NoError(t, emptyErr)
	require.NoError(t, deletedErr)
	assert.True(t, empty)
	assert.False(t, deleted)
}

func idsOf(
	records []record.Record,
) (
	ids []string,
) {
	ids = make([]string, 0, len(records))
	for _, row := range records {
		ids = append(ids, row.ID)
	}
	return ids
}
