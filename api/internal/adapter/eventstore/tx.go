package eventstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/char2cs/asynx/models"
)

const (
	sqliteConstraint     = 19
	sqliteCodeMask       = 0xff
	opAppend             = "eventstore: append"
	opDeleteStream       = "eventstore: delete stream"
	opDropDeliveries     = "eventstore: drop deliveries"
	opPutReceipt         = "eventstore: put receipt"
	opEnqueueDelivery    = "eventstore: enqueue delivery"
	insertEventQuery     = "INSERT INTO events (aggregate_id, version, data) VALUES (?, ?, ?)"
	deleteStreamQuery    = "DELETE FROM events WHERE aggregate_id = ?"
	dropDeliveriesQuery  = "DELETE FROM deliveries WHERE aggregate_id = ?"
	insertReceiptQuery   = "INSERT INTO receipts (command_id, accepted, aggregate_id, event_id, version, rejection) VALUES (?, ?, ?, ?, ?, ?)"
	enqueueDeliveryQuery = "INSERT INTO deliveries (aggregate_id, version) VALUES (?, ?)"
)

type tx struct {
	tx *sql.Tx
}

func (t *tx) Native() any { return t.tx }

func (t *tx) Append(
	ctx context.Context,
	streamID string,
	version int64,
	data []byte,
) error {
	err := t.exec(ctx, insertEventQuery, streamID, version, data)
	if isConstraint(err) {
		return fmt.Errorf("%w: version conflict (%s, v%d)", models.ErrPipelineFailed, streamID, version)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", opAppend, err)
	}
	return nil
}

func (t *tx) DeleteStream(
	ctx context.Context,
	streamID string,
) error {
	if err := t.exec(ctx, deleteStreamQuery, streamID); err != nil {
		return fmt.Errorf("%s: %w", opDeleteStream, err)
	}
	return nil
}

func (t *tx) DropDeliveries(
	ctx context.Context,
	aggregateID string,
) error {
	if err := t.exec(ctx, dropDeliveriesQuery, aggregateID); err != nil {
		return fmt.Errorf("%s: %w", opDropDeliveries, err)
	}
	return nil
}

func (t *tx) PutReceipt(
	ctx context.Context,
	commandID string,
	r models.Receipt,
) error {
	err := t.exec(ctx, insertReceiptQuery,
		commandID, r.Accepted, r.AggregateID, r.EventID, r.Version, r.Rejection)
	if isConstraint(err) {
		return fmt.Errorf("%w: %s", models.ErrDuplicateReceipt, commandID)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", opPutReceipt, err)
	}
	return nil
}

func (t *tx) EnqueueDelivery(
	ctx context.Context,
	aggregateID string,
	version int64,
) error {
	if err := t.exec(ctx, enqueueDeliveryQuery, aggregateID, version); err != nil {
		return fmt.Errorf("%s: %w", opEnqueueDelivery, err)
	}
	return nil
}

func (t *tx) exec(
	ctx context.Context,
	query string,
	args ...any,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := t.tx.ExecContext(ctx, query, args...)
	return err
}

func isConstraint(
	err error,
) bool {
	var coded interface{ Code() int }
	return errors.As(err, &coded) && coded.Code()&sqliteCodeMask == sqliteConstraint
}
