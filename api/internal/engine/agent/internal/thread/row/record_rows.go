package row

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

const (
	createTable = `CREATE TABLE IF NOT EXISTS thread_records (
		id TEXT PRIMARY KEY,
		space_id TEXT NOT NULL,
		data BLOB NOT NULL
	)`
	createIndex = `CREATE INDEX IF NOT EXISTS thread_records_space ON thread_records (space_id)`
	upsertRow   = `INSERT INTO thread_records (id, space_id, data) VALUES (?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET space_id = excluded.space_id, data = excluded.data`
	deleteRow    = `DELETE FROM thread_records WHERE id = ?`
	selectOne    = `SELECT data FROM thread_records WHERE id = ?`
	SelectAll    = `SELECT data FROM thread_records ORDER BY id`
	SelectSpace  = `SELECT data FROM thread_records WHERE space_id = ? ORDER BY id`
	createStones = `CREATE TABLE IF NOT EXISTS thread_tombstones (id TEXT PRIMARY KEY)`
	insertStone  = `INSERT OR IGNORE INTO thread_tombstones (id) VALUES (?)`
	countStone   = `SELECT COUNT(*) FROM thread_tombstones WHERE id = ?`
	countRows    = `SELECT COUNT(*) FROM thread_records`
)

type Rows struct {
	db *sql.DB
}

func Open(
	ctx context.Context,
	db *sql.DB,
) (
	Rows,
	error,
) {
	for _, ddl := range []string{createTable, createIndex, createStones} {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return Rows{}, fmt.Errorf("thread: records: migrate: %w", err)
		}
	}
	return Rows{db: db}, nil
}

func (r Rows) Save(
	ctx context.Context,
	conn recordExecer,
	record threadrecord.Record,
) error {
	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("thread: records: encode %s: %w", record.ID, err)
	}
	if _, err := conn.ExecContext(ctx, upsertRow, record.ID, record.SpaceID, data); err != nil {
		return fmt.Errorf("thread: records: save %s: %w", record.ID, err)
	}
	return nil
}

func (r Rows) Remove(
	ctx context.Context,
	conn recordExecer,
	id string,
) error {
	if _, err := conn.ExecContext(ctx, deleteRow, id); err != nil {
		return fmt.Errorf("thread: records: remove %s: %w", id, err)
	}
	if _, err := conn.ExecContext(ctx, insertStone, id); err != nil {
		return fmt.Errorf("thread: records: tombstone %s: %w", id, err)
	}
	return nil
}

func (r Rows) Deleted(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	var count int
	if err := r.db.QueryRowContext(ctx, countStone, id).Scan(&count); err != nil {
		return false, fmt.Errorf("thread: records: deleted %q: %w", id, err)
	}
	return count > 0, nil
}

func (r Rows) Find(
	ctx context.Context,
	id string,
) (
	threadrecord.Record,
	error,
) {
	var data []byte
	err := r.db.QueryRowContext(ctx, selectOne, id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return threadrecord.Record{}, fmt.Errorf("thread: records: get %q: %w", id, fault.ErrNotFound)
	}
	if err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: records: get %q: %w", id, err)
	}
	return decode(data)
}

func (r Rows) List(
	ctx context.Context,
	query string,
	args ...any,
) (
	records []threadrecord.Record,
	err error,
) {
	found, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("thread: records: list: %w", err)
	}
	defer func() { err = errors.Join(err, found.Close()) }()
	records = []threadrecord.Record{}
	for found.Next() {
		var data []byte
		if err := found.Scan(&data); err != nil {
			return nil, fmt.Errorf("thread: records: list: %w", err)
		}
		record, err := decode(data)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("thread: records: list: %w", err)
	}
	return records, nil
}

func (r Rows) Empty(
	ctx context.Context,
) (
	bool,
	error,
) {
	var count int
	if err := r.db.QueryRowContext(ctx, countRows).Scan(&count); err != nil {
		return false, fmt.Errorf("thread: records: count: %w", err)
	}
	return count == 0, nil
}

func decode(
	data []byte,
) (
	record threadrecord.Record,
	err error,
) {
	if err = json.Unmarshal(data, &record); err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: records: decode: %w", err)
	}
	return record, nil
}

func (r Rows) Put(
	ctx context.Context,
	record threadrecord.Record,
) error {
	return r.Save(ctx, r.db, record)
}
