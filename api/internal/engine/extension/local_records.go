package extension

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"

	glebarez "github.com/glebarez/sqlite"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	recordsTable   = "registry_records"
	readOnlyQuery  = "mode=ro"
	tableExists    = "SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?"
	selectBodies   = "SELECT body FROM " + recordsTable + " ORDER BY key"
	recordsFailure = "extension: read records: %w"
	fileURLScheme  = "file"
)

func (l *Local) Records(
	ctx context.Context,
) (
	records []registry.Record,
	err error,
) {
	if _, err = os.Stat(l.database); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(recordsFailure, err)
	}
	records, err = l.readRecords(ctx)
	if err != nil {
		return nil, fmt.Errorf(recordsFailure, err)
	}
	return records, nil
}

func (l *Local) readRecords(
	ctx context.Context,
) (
	records []registry.Record,
	err error,
) {
	db, err := sql.Open(glebarez.DriverName, (&url.URL{Scheme: fileURLScheme, Path: l.database, RawQuery: readOnlyQuery}).String())
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	var present int
	err = db.QueryRowContext(ctx, tableExists, recordsTable).Scan(&present)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return scanRecords(ctx, db)
}

func scanRecords(
	ctx context.Context,
	db *sql.DB,
) (
	records []registry.Record,
	err error,
) {
	rows, err := db.QueryContext(ctx, selectBodies)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var body []byte
		if err = rows.Scan(&body); err != nil {
			return nil, err
		}
		var held registry.Record
		if err = json.Unmarshal(body, &held); err != nil {
			return nil, err
		}
		records = append(records, held)
	}
	return records, rows.Err()
}
