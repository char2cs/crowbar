package chatdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func TableColumns(
	ctx context.Context,
	db *sql.DB,
	table string,
) (
	_ ColumnSet,
	err error,
) {
	rows, err := db.QueryContext(ctx, "SELECT name FROM pragma_table_info(?)", table)
	if err != nil {
		return nil, fmt.Errorf("chatledger: %s: %w", table, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	has := ColumnSet{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("chatledger: %s: %w", table, err)
		}
		has[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("chatledger: %s: %w", table, err)
	}
	return has, nil
}

func QueryLegacy(
	ctx context.Context,
	open func(path string) (*sql.DB, bool, error),
	path string,
	table string,
	scan func(*sql.Rows) error,
	query func(has ColumnSet) string,
	args ...any,
) (err error) {
	db, ok, err := open(path)
	if err != nil || !ok {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	has, err := TableColumns(ctx, db, table)
	if err != nil || len(has) == 0 {
		return err
	}
	rows, err := db.QueryContext(ctx, query(has), args...)
	if err != nil {
		return fmt.Errorf("chatledger: %s: %w", table, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("chatledger: %s: %w", table, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("chatledger: %s: %w", table, err)
	}
	return nil
}
