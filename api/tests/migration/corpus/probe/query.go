package probe

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "github.com/glebarez/go-sqlite"
	"github.com/stretchr/testify/require"
)

func StateFile(
	home string,
	parts ...string,
) string {
	return filepath.Join(append([]string{home, "state"}, parts...)...)
}

func Texts(
	t *testing.T,
	path string,
	query string,
) (
	values []string,
) {
	t.Helper()
	rows, err := OpenRead(t, path).QueryContext(t.Context(), query)
	require.NoError(t, err)
	for rows.Next() {
		var value string
		require.NoError(t, rows.Scan(&value))
		values = append(values, value)
	}
	require.NoError(t, rows.Err())
	require.NoError(t, rows.Close())
	return values
}

func OpenRead(
	t *testing.T,
	path string,
) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func Count(
	t *testing.T,
	path string,
	query string,
	args ...any,
) (
	n int,
) {
	t.Helper()
	require.NoError(t, OpenRead(t, path).QueryRowContext(t.Context(), query, args...).Scan(&n))
	return n
}
