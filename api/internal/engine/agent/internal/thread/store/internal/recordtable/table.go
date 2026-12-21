package recordtable

import (
	"context"
	"database/sql"
	"fmt"
)

func Open(
	ctx context.Context,
	db *sql.DB,
) (
	Records,
	error,
) {
	for _, ddl := range []string{createTable, createIndex, createStones} {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return Records{}, fmt.Errorf("thread: records: migrate: %w", err)
		}
	}
	return Records{db: db}, nil
}
