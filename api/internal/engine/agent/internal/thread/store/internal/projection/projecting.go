package projection

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/event"
)

type projecting struct {
	rows    Writer
	emitter event.Emitter
	folders Folders
}

func New(
	rows Writer,
	emitter event.Emitter,
	folders Folders,
) Projection {
	return projecting{rows: rows, emitter: emitter, folders: folders}
}

func (p projecting) Project(
	ctx context.Context,
	tx asynxModels.Tx,
	evt asynxModels.Event[record.Record],
) error {
	conn, ok := tx.Native().(*sql.Tx)
	if !ok {
		return fmt.Errorf("thread: project %s: transaction is %T, not *sql.Tx", evt.AggregateID, tx.Native())
	}
	if err := p.write(ctx, conn, evt); err != nil {
		return err
	}
	left, err := p.deletedFrom(ctx, evt)
	if err != nil {
		return err
	}
	fact, err := factOf(evt, left)
	if err != nil {
		return err
	}
	if err := p.emitter.Emit(ctx, conn, fact); err != nil {
		return fmt.Errorf("thread: project %s v%d: emit: %w", evt.AggregateID, evt.Version, err)
	}
	return nil
}

func (p projecting) write(
	ctx context.Context,
	conn *sql.Tx,
	evt asynxModels.Event[record.Record],
) error {
	if evt.EventName == asynxModels.ForgetEventName {
		return p.rows.Remove(ctx, conn, evt.AggregateID)
	}
	return p.rows.Save(ctx, conn, evt.Aggregate)
}

func (p projecting) deletedFrom(
	ctx context.Context,
	evt asynxModels.Event[record.Record],
) (
	left placing,
	err error,
) {
	if evt.EventName != asynxModels.ForgetEventName {
		return placing{}, nil
	}
	id := thread.ID(evt.AggregateID)
	if left.FolderID, err = p.folders.FolderOf(ctx, id); err != nil {
		return placing{}, fmt.Errorf("thread: project %s: folder: %w", evt.AggregateID, err)
	}
	if left.FolderOwner, err = p.folders.OwnerOf(ctx, id); err != nil {
		return placing{}, fmt.Errorf("thread: project %s: folder owner: %w", evt.AggregateID, err)
	}
	return left, nil
}
