package chat_test

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
)

func rowOf(
	t *testing.T,
	values ...any,
) *sql.Rows {
	t.Helper()
	db := ledgercorpus.Writable(t, filepath.Join(t.TempDir(), "cells.db"), "CREATE TABLE t (a, b, c, d)")
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	_, err := db.ExecContext(t.Context(), "INSERT INTO t VALUES (?, ?, ?, ?)", values...)
	require.NoError(t, err)
	rows, err := db.QueryContext(t.Context(), "SELECT a, b, c, d FROM t")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rows.Close()) })
	require.True(t, rows.Next())
	require.NoError(t, rows.Err())
	return rows
}

func TestCells_ReadsTypedValues(t *testing.T) {
	cursor := rowOf(t, "name", "42", "true", "2024-01-02T03:04:05+02:00")
	require.NoError(t, cursor.Err())
	c, err := chat.ScanCells(cursor, 4, keep)
	require.NoError(t, err)
	assert.Equal(t, "name", c.Str())
	assert.Equal(t, int64(42), c.Int("n"))
	assert.True(t, c.Flag("f"))
	assert.True(t, time.Date(2024, 1, 2, 1, 4, 5, 0, time.UTC).Equal(c.Time("at")))
	assert.NoError(t, c.Err)
}

func TestCells_ReportsFirstBadValue(t *testing.T) {
	cases := map[string]struct {
		values  []any
		read    func(*chat.Row)
		message string
	}{
		"integer": {[]any{"x"}, func(c *chat.Row) { c.Int("n") }, `n "x": not an integer`},
		"boolean": {[]any{"maybe"}, func(c *chat.Row) { c.Flag("f") }, `f "maybe": not a boolean`},
		"time":    {[]any{"later"}, func(c *chat.Row) { c.OptTime("at") }, `at "later": not an RFC 3339 time`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cursor := rowOf(t, append(tc.values, nil, nil, nil)...)
			require.NoError(t, cursor.Err())
			c, err := chat.ScanCells(cursor, 4, keep)
			require.NoError(t, err)
			tc.read(c)
			require.Error(t, c.Err)
			assert.Contains(t, c.Err.Error(), tc.message)
		})
	}
}

func TestCells_NullTimeIsAbsent(t *testing.T) {
	cursor := rowOf(t, nil, nil, nil, nil)
	require.NoError(t, cursor.Err())
	c, err := chat.ScanCells(cursor, 4, keep)
	require.NoError(t, err)
	assert.Nil(t, c.OptTime("at"))
	assert.NoError(t, c.Err)
}
