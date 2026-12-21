package row

import (
	"context"
	"database/sql"
	"fmt"
)

type Table struct {
	Reads
	Lists
	Writes
}

func Open(
	ctx context.Context,
	db *sql.DB,
) (
	Table,
	error,
) {
	for _, ddl := range []string{createTable, createIndex, createStones} {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return Table{}, fmt.Errorf("thread: records: migrate: %w", err)
		}
	}
	rows := sqlRows{db: db}
	return Table{Reads: rows, Lists: rows, Writes: rows}, nil
}
