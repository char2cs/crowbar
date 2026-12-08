package thread

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	createTombstones = `CREATE TABLE IF NOT EXISTS thread_tombstones (id TEXT PRIMARY KEY)`
	insertTombstone  = `INSERT OR IGNORE INTO thread_tombstones (id) VALUES (?)`
	selectTombstone  = `SELECT COUNT(*) FROM thread_tombstones WHERE id = ?`
)

type deleteTombstones struct {
	db *sql.DB
}

func openTombstones(
	ctx context.Context,
	db *sql.DB,
) (
	deleteTombstones,
	error,
) {
	if _, err := db.ExecContext(ctx, createTombstones); err != nil {
		return deleteTombstones{}, fmt.Errorf("thread: tombstones: migrate: %w", err)
	}
	return deleteTombstones{db: db}, nil
}

func (s deleteTombstones) add(
	ctx context.Context,
	id string,
) error {
	if _, err := s.db.ExecContext(ctx, insertTombstone, id); err != nil {
		return fmt.Errorf("thread: tombstones: add %s: %w", id, err)
	}
	return nil
}

func (s deleteTombstones) has(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	var count int
	if err := s.db.QueryRowContext(ctx, selectTombstone, id).Scan(&count); err != nil {
		return false, fmt.Errorf("thread: tombstones: has %s: %w", id, err)
	}
	return count > 0, nil
}
