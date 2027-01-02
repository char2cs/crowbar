package mover

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxmodels "github.com/char2cs/asynx/models"
)

func (o *moving) end(
	ctx context.Context,
	id string,
	requestID string,
	cause error,
) error {
	if cause == nil || staysOpen(cause) {
		return cause
	}
	move, err := o.pendingMove(ctx, id, requestID)
	if errors.Is(err, modelrecord.ErrNoPendingMove) {
		return cause
	}
	if err != nil {
		return errors.Join(cause, err)
	}
	slog.WarnContext(ctx, "thread: a move was not carried out", "thread", id, "move", requestID, "err", cause)
	var undone error
	if move.Phase == runner.MoveApplying {
		undone = o.undo(ctx, id, move)
	}
	return errors.Join(cause, undone, o.FailMove(ctx, id, requestID, reasonOf(cause)))
}

func staysOpen(
	cause error,
) bool {
	waits := errors.Is(cause, modelledger.ErrMoveWaits) || errors.Is(cause, modelrecord.ErrMoveTargetBusy)
	return waits || errors.Is(cause, asynxmodels.ErrShuttingDown)
}

func reasonOf(
	cause error,
) string {
	if said, coded := problem.Said(cause); coded {
		return said
	}
	said, _ := problem.Said(modelrecord.ErrMoveBroken)
	return said
}

func (o *moving) undo(
	ctx context.Context,
	id string,
	move runner.Move,
) error {
	record, err := o.records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: undo move %s: %w", id, err)
	}
	return errors.Join(o.workWhereItWas(ctx, record, move), o.standWhereItWas(ctx, record, move))
}

func (o *moving) workWhereItWas(
	ctx context.Context,
	record modelrecord.Record,
	move runner.Move,
) error {
	if record.Cwd == move.FromDir {
		return nil
	}
	if _, err := o.records.Apply(ctx, Relocate{ThreadID: record.ID, Cwd: move.FromDir}); err != nil {
		return fmt.Errorf("thread: undo move %s: cwd: %w", record.ID, err)
	}
	return nil
}

func (o *moving) standWhereItWas(
	ctx context.Context,
	record modelrecord.Record,
	move runner.Move,
) error {
	from := move.Origin()
	if from == nil {
		return nil
	}
	if err := o.placement.Put(ctx, record.SpaceID, domainthread.ID(record.ID), folder.Drop{At: *from}); err != nil {
		return fmt.Errorf("thread: undo move %s: place: %w", record.ID, err)
	}
	return nil
}
