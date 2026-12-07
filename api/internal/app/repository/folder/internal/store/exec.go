package store

import (
	"context"
	"database/sql"
	"fmt"
)

func exec(
	ctx context.Context,
	conn *sql.Tx,
	query string,
	args ...any,
) error {
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("exec: %w", err)
	}
	return nil
}
