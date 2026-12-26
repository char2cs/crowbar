package eventstore

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventEntry_TableHoldsAggregateVersionAndData(t *testing.T) {
	es := openTemp(t)
	assert.ElementsMatch(t, []string{"aggregate_id", "version", "data"}, tableColumns(t, es.db, "events"))
}

func tableColumns(
	t *testing.T,
	db *sql.DB,
	table string,
) (columns []string) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), "SELECT name FROM pragma_table_info(?)", table)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rows.Close()) })
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		columns = append(columns, name)
	}
	require.NoError(t, rows.Err())
	return columns
}
