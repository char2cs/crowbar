package recordtable

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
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
	selectAll    = `SELECT data FROM thread_records ORDER BY id`
	selectSpace  = `SELECT data FROM thread_records WHERE space_id = ? ORDER BY id`
	selectIDs    = `SELECT id FROM thread_records WHERE space_id = ? ORDER BY id`
	createStones = `CREATE TABLE IF NOT EXISTS thread_tombstones (id TEXT PRIMARY KEY)`
	insertStone  = `INSERT OR IGNORE INTO thread_tombstones (id) VALUES (?)`
	countStone   = `SELECT COUNT(*) FROM thread_tombstones WHERE id = ?`
	countRows    = `SELECT COUNT(*) FROM thread_records`
)

type Records struct {
	db *sql.DB
}

func (r Records) Save(
	ctx context.Context,
	tx *sql.Tx,
	record modelrecord.Record,
) error {
	return r.save(ctx, tx, record)
}

func (r Records) save(
	ctx context.Context,
	conn execer,
	record modelrecord.Record,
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

func (r Records) Remove(
	ctx context.Context,
	conn *sql.Tx,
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

func (r Records) Deleted(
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

func (r Records) Find(
	ctx context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	var data []byte
	err := r.db.QueryRowContext(ctx, selectOne, id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return modelrecord.Record{}, fmt.Errorf("thread: records: get %q: %w", id, modelrecord.ErrNotFound)
	}
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: records: get %q: %w", id, err)
	}
	return decode(data)
}

func (r Records) List(
	ctx context.Context,
) (
	[]modelrecord.Record,
	error,
) {
	return r.query(ctx, selectAll)
}

func (r Records) ListBySpace(
	ctx context.Context,
	spaceID string,
) (
	[]modelrecord.Record,
	error,
) {
	return r.query(ctx, selectSpace, spaceID)
}

func (r Records) IDsBySpace(
	ctx context.Context,
	spaceID string,
) (
	ids []string,
	err error,
) {
	found, err := r.db.QueryContext(ctx, selectIDs, spaceID)
	if err != nil {
		return nil, fmt.Errorf("thread: records: ids of %s: %w", spaceID, err)
	}
	defer func() { err = errors.Join(err, found.Close()) }()
	ids = []string{}
	for found.Next() {
		var id string
		if err := found.Scan(&id); err != nil {
			return nil, fmt.Errorf("thread: records: ids of %s: %w", spaceID, err)
		}
		ids = append(ids, id)
	}
	if err := found.Err(); err != nil {
		return nil, fmt.Errorf("thread: records: ids of %s: %w", spaceID, err)
	}
	return ids, nil
}

func (r Records) query(
	ctx context.Context,
	query string,
	args ...any,
) (
	records []modelrecord.Record,
	err error,
) {
	found, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("thread: records: list: %w", err)
	}
	defer func() { err = errors.Join(err, found.Close()) }()
	records = []modelrecord.Record{}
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

func (r Records) Empty(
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
	record modelrecord.Record,
	err error,
) {
	if err = json.Unmarshal(data, &record); err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: records: decode: %w", err)
	}
	return record, nil
}

func (r Records) Put(
	ctx context.Context,
	record modelrecord.Record,
) error {
	return r.save(ctx, r.db, record)
}
