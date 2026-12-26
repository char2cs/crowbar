package eventstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/char2cs/asynx/models"
)

const (
	opReadFrom          = "eventstore: read from"
	opReadRange         = "eventstore: read range"
	opAggregateIDs      = "eventstore: aggregate ids"
	opGetReceipt        = "eventstore: get receipt"
	opPendingDeliveries = "eventstore: pending deliveries"
	opAckDelivery       = "eventstore: ack delivery"
	opAtomically        = "eventstore: atomically"
)

type eventStore struct {
	db *sql.DB
}

func (s *eventStore) ReadFrom(
	ctx context.Context,
	streamID string,
	fromVersion int64,
) (
	blobs [][]byte,
	err error,
) {
	return queryAll(ctx, s.db, opReadFrom, scanBlob,
		"SELECT data FROM events WHERE aggregate_id = ? AND version >= ? ORDER BY version",
		streamID, fromVersion)
}

func (s *eventStore) ReadRange(
	ctx context.Context,
	streamID string,
	fromVersion int64,
	count int64,
) (
	blobs [][]byte,
	err error,
) {
	return queryAll(ctx, s.db, opReadRange, scanBlob,
		"SELECT data FROM events WHERE aggregate_id = ? AND version >= ? ORDER BY version LIMIT ?",
		streamID, fromVersion, count)
}

func (s *eventStore) AggregateIDs(
	ctx context.Context,
) (
	ids []string,
	err error,
) {
	return queryAll(ctx, s.db, opAggregateIDs, scanString,
		"SELECT DISTINCT aggregate_id FROM events")
}

func (s *eventStore) GetReceipt(
	ctx context.Context,
	commandID string,
) (
	receipt models.Receipt,
	found bool,
	err error,
) {
	if err = ctx.Err(); err != nil {
		return models.Receipt{}, false, fmt.Errorf("%s: %w", opGetReceipt, err)
	}
	err = s.db.QueryRowContext(ctx,
		"SELECT accepted, aggregate_id, event_id, version, rejection FROM receipts WHERE command_id = ?",
		commandID,
	).Scan(&receipt.Accepted, &receipt.AggregateID, &receipt.EventID, &receipt.Version, &receipt.Rejection)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Receipt{}, false, nil
	}
	if err != nil {
		return models.Receipt{}, false, fmt.Errorf("%s: %w", opGetReceipt, err)
	}
	return receipt, true, nil
}

func (s *eventStore) PendingDeliveries(
	ctx context.Context,
	limit int,
) (
	pending []models.Delivery,
	err error,
) {
	return queryAll(ctx, s.db, opPendingDeliveries, scanDelivery,
		"SELECT aggregate_id, version FROM deliveries ORDER BY seq LIMIT ?", limit)
}

func (s *eventStore) AckDelivery(
	ctx context.Context,
	aggregateID string,
	version int64,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", opAckDelivery, err)
	}
	_, err := s.db.ExecContext(ctx,
		"DELETE FROM deliveries WHERE aggregate_id = ? AND version = ?", aggregateID, version)
	if err != nil {
		return fmt.Errorf("%s: %w", opAckDelivery, err)
	}
	return nil
}

func (s *eventStore) Atomically(
	ctx context.Context,
	fn func(tx models.Tx) error,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", opAtomically, err)
	}
	sqlTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("eventstore: begin: %w", err)
	}
	if err := fn(&tx{tx: sqlTx}); err != nil {
		return rollback(sqlTx, err)
	}
	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("eventstore: commit: %w", err)
	}
	return nil
}

func (s *eventStore) Close() error {
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("eventstore: close: %w", err)
	}
	return nil
}

func rollback(
	sqlTx *sql.Tx,
	cause error,
) error {
	if rbErr := sqlTx.Rollback(); rbErr != nil {
		return errors.Join(cause, fmt.Errorf("eventstore: rollback: %w", rbErr))
	}
	return cause
}

func queryAll[T any](
	ctx context.Context,
	db *sql.DB,
	op string,
	scan func(*sql.Rows) (T, error),
	query string,
	args ...any,
) (
	items []T,
	err error,
) {
	if err = ctx.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	items = []T{}
	for rows.Next() {
		item, scanErr := scan(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, scanErr)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return items, nil
}

func scanBlob(
	rows *sql.Rows,
) (
	data []byte,
	err error,
) {
	err = rows.Scan(&data)
	return data, err
}

func scanString(
	rows *sql.Rows,
) (
	value string,
	err error,
) {
	err = rows.Scan(&value)
	return value, err
}

func scanDelivery(
	rows *sql.Rows,
) (
	delivery models.Delivery,
	err error,
) {
	err = rows.Scan(&delivery.AggregateID, &delivery.Version)
	return delivery, err
}
