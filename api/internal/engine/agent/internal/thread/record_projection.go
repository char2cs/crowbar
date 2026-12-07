package thread

import (
	"context"
	"database/sql"
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type recordProjection struct {
	rows    recordRows
	emitter port.Emitter
}

func (p recordProjection) project(
	ctx context.Context,
	tx asynxModels.Tx,
	evt asynxModels.Event[Record],
) error {
	conn, ok := tx.Native().(*sql.Tx)
	if !ok {
		return fmt.Errorf("thread: project %s: transaction is %T, not *sql.Tx", evt.AggregateID, tx.Native())
	}
	if err := p.write(ctx, conn, evt); err != nil {
		return err
	}
	fact, err := factOf(evt)
	if err != nil {
		return err
	}
	if err := p.emitter.Emit(ctx, conn, fact); err != nil {
		return fmt.Errorf("thread: project %s v%d: emit: %w", evt.AggregateID, evt.Version, err)
	}
	return nil
}

func (p recordProjection) write(
	ctx context.Context,
	conn *sql.Tx,
	evt asynxModels.Event[Record],
) error {
	if evt.EventName == asynxModels.ForgetEventName {
		return p.rows.remove(ctx, conn, evt.AggregateID)
	}
	return p.rows.save(ctx, conn, evt.Aggregate)
}
