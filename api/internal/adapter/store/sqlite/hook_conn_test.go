package sqlite_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

const (
	outboxTable  = "CREATE TABLE outbox (seq INTEGER PRIMARY KEY AUTOINCREMENT, fact BLOB NOT NULL)"
	outboxInsert = "INSERT INTO outbox (fact) VALUES (?)"
)

type execer interface {
	ExecContext(
		ctx context.Context,
		query string,
		args ...any,
	) (
		sql.Result,
		error,
	)
}

func hookedDB(
	t *testing.T,
	seen *[]string,
) *sql.DB {
	t.Helper()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "hooked.db"), sqlite.WithCommitHook(func(fact string) {
		*seen = append(*seen, fact)
	}))
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	_, err = pool.ExecContext(t.Context(), outboxTable)
	require.NoError(t, err)
	return pool
}

func insertFact(
	t *testing.T,
	exec execer,
	fact any,
) {
	t.Helper()
	_, err := exec.ExecContext(t.Context(), outboxInsert, fact)
	require.NoError(t, err)
}

func TestCommitHook_AutocommitReportsAtOnce(
	t *testing.T,
) {
	tests := []struct {
		name  string
		facts []any
		want  []string
	}{
		{name: "named fact", facts: []any{[]byte(`{"name":"setting.put"}`)}, want: []string{"setting.put"}},
		{name: "unreadable names are empty", facts: []any{[]byte(`nope`), "text"}, want: []string{"", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen []string
			db := hookedDB(t, &seen)

			insertFacts(t, db, tt.facts)

			assert.Equal(t, tt.want, seen)
		})
	}
}

func TestCommitHook_OtherTablesReportNothing(
	t *testing.T,
) {
	var seen []string
	db := hookedDB(t, &seen)

	_, err := db.ExecContext(t.Context(), "CREATE TABLE other (v BLOB)")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "INSERT INTO other (v) VALUES (?)", []byte(`{"name":"x"}`))
	require.NoError(t, err)

	assert.Empty(t, seen)
}

func insertFacts(
	t *testing.T,
	exec execer,
	facts []any,
) {
	t.Helper()
	for _, fact := range facts {
		insertFact(t, exec, fact)
	}
}
