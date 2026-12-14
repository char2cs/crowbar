package sqlite_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommitHook_TransactionsReportOnlyWhenCommitted(
	t *testing.T,
) {
	tests := []struct {
		name   string
		finish func(*testing.T, *sql.Tx)
		want   []string
	}{
		{name: "commit reports each fact in order", finish: commit, want: []string{"folder.created", "folder.moved"}},
		{name: "rollback reports nothing", finish: rollback},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen []string
			db := hookedDB(t, &seen)
			tx, err := db.BeginTx(t.Context(), nil)
			require.NoError(t, err)
			insertFact(t, tx, []byte(`{"name":"folder.created"}`))
			insertFact(t, tx, []byte(`{"name":"folder.moved"}`))
			assert.Empty(t, seen)

			tt.finish(t, tx)

			assert.Equal(t, tt.want, seen)
		})
	}
}

func commit(
	t *testing.T,
	tx *sql.Tx,
) {
	t.Helper()
	require.NoError(t, tx.Commit())
}

func rollback(
	t *testing.T,
	tx *sql.Tx,
) {
	t.Helper()
	require.NoError(t, tx.Rollback())
}
