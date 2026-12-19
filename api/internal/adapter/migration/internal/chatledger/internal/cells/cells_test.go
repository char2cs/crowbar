package cells_test

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/cells"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/fixture"
)

func rowOf(
	t *testing.T,
	values ...any,
) *sql.Rows {
	t.Helper()
	db := fixture.Writable(t, filepath.Join(t.TempDir(), "cells.db"), "CREATE TABLE t (a, b, c, d)")
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	_, err := db.ExecContext(t.Context(), "INSERT INTO t VALUES (?, ?, ?, ?)", values...)
	require.NoError(t, err)
	rows, err := db.QueryContext(t.Context(), "SELECT a, b, c, d FROM t")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rows.Close()) })
	require.True(t, rows.Next())
	return rows
}

func TestCells_ReadsTypedValues(t *testing.T) {
	c, err := cells.ScanCells(rowOf(t, "name", "42", "true", "2024-01-02T03:04:05+02:00"), 4)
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
		read    func(*cells.Row)
		message string
	}{
		"integer": {[]any{"x"}, func(c *cells.Row) { c.Int("n") }, `n "x": not an integer`},
		"boolean": {[]any{"maybe"}, func(c *cells.Row) { c.Flag("f") }, `f "maybe": not a boolean`},
		"time":    {[]any{"later"}, func(c *cells.Row) { c.OptTime("at") }, `at "later": not an RFC 3339 time`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := cells.ScanCells(rowOf(t, append(tc.values, nil, nil, nil)...), 4)
			require.NoError(t, err)
			tc.read(c)
			require.Error(t, c.Err)
			assert.Contains(t, c.Err.Error(), tc.message)
		})
	}
}

func TestCells_NullTimeIsAbsent(t *testing.T) {
	c, err := cells.ScanCells(rowOf(t, nil, nil, nil, nil), 4)
	require.NoError(t, err)
	assert.Nil(t, c.OptTime("at"))
	assert.NoError(t, c.Err)
}
