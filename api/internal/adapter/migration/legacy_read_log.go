package migration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/glebarez/sqlite"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

var errLegacyLogReadOnly = errors.New("migration: the legacy event log is read-only")

type legacyReadLog struct {
	db *sql.DB
}

func openLegacyReadLog(
	path string,
) (
	log *legacyReadLog,
	err error,
) {
	db, err := sql.Open(sqlite.DriverName, storesqlite.ReadOnlyDSN(path))
	if err != nil {
		return nil, fmt.Errorf("migration: open %s read-only: %w", path, err)
	}
	return &legacyReadLog{db: db}, nil
}

func (l *legacyReadLog) ReadFrom(
	ctx context.Context,
	streamID string,
	fromVersion int64,
) (
	blobs [][]byte,
	err error,
) {
	return l.blobs(ctx,
		"SELECT data FROM events WHERE aggregate_id = ? AND version >= ? ORDER BY version",
		streamID, fromVersion)
}

func (l *legacyReadLog) ReadRange(
	ctx context.Context,
	streamID string,
	fromVersion int64,
	count int64,
) (
	blobs [][]byte,
	err error,
) {
	return l.blobs(ctx,
		"SELECT data FROM events WHERE aggregate_id = ? AND version >= ? ORDER BY version LIMIT ?",
		streamID, fromVersion, count)
}

func (l *legacyReadLog) AggregateIDs(
	ctx context.Context,
) (
	ids []string,
	err error,
) {
	rows, err := l.db.QueryContext(ctx, "SELECT DISTINCT aggregate_id FROM events")
	if err != nil {
		return nil, fmt.Errorf("migration: list aggregates: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("migration: scan aggregate: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (l *legacyReadLog) GetReceipt(
	context.Context,
	string,
) (
	receipt asynxModels.Receipt,
	found bool,
	err error,
) {
	return asynxModels.Receipt{}, false, nil
}

func (l *legacyReadLog) PendingDeliveries(
	context.Context,
	int,
) (
	pending []asynxModels.Delivery,
	err error,
) {
	return nil, nil
}

func (l *legacyReadLog) AckDelivery(
	context.Context,
	string,
	int64,
) error {
	return errLegacyLogReadOnly
}

func (l *legacyReadLog) Atomically(
	context.Context,
	func(tx asynxModels.Tx) error,
) error {
	return errLegacyLogReadOnly
}

func (l *legacyReadLog) Close() error {
	if err := l.db.Close(); err != nil {
		return fmt.Errorf("migration: close legacy log: %w", err)
	}
	return nil
}

func (l *legacyReadLog) blobs(
	ctx context.Context,
	query string,
	args ...any,
) (
	blobs [][]byte,
	err error,
) {
	rows, err := l.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("migration: read events: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	blobs = [][]byte{}
	for rows.Next() {
		var data []byte
		if err = rows.Scan(&data); err != nil {
			return nil, fmt.Errorf("migration: scan event: %w", err)
		}
		blobs = append(blobs, data)
	}
	return blobs, rows.Err()
}
