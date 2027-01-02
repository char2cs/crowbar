package mover

import (
	"context"
	"fmt"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (o *moving) ApplyMove(
	ctx context.Context,
	id string,
	requestID string,
	note string,
) (
	err error,
) {
	ctx = context.WithoutCancel(ctx)
	err = modelrecord.ErrMoveBroken
	defer func() {
		err = o.end(ctx, id, requestID, err)
	}()
	err = o.carryOut(ctx, id, requestID, note)
	return err
}

func (o *moving) carryOut(
	ctx context.Context,
	id string,
	requestID string,
	note string,
) error {
	record, err := o.records.Get(ctx, id)
	if err != nil {
		return err
	}
	move, err := o.pendingMove(ctx, id, requestID)
	if err != nil {
		return err
	}
	applying, err := o.begin(ctx, record, move, note)
	if err != nil {
		return err
	}
	if err := o.place(ctx, record, applying); err != nil {
		return err
	}
	return o.finish(ctx, id, applying)
}

func (o *moving) place(
	ctx context.Context,
	record modelrecord.Record,
	applying runner.Move,
) error {
	if err := o.stand(ctx, record, applying); err != nil {
		return fmt.Errorf("thread: apply move %s: place: %w", record.ID, err)
	}
	if record.Cwd == applying.ToDir {
		return nil
	}
	if _, err := o.records.Apply(ctx, Relocate{ThreadID: record.ID, Cwd: applying.ToDir}); err != nil {
		return fmt.Errorf("thread: apply move %s: cwd: %w", record.ID, err)
	}
	return nil
}

func (o *moving) stand(
	ctx context.Context,
	record modelrecord.Record,
	applying runner.Move,
) error {
	id := domainthread.ID(record.ID)
	if applying.IsByUser() {
		return o.placement.Put(ctx, record.SpaceID, id, applying.Drop())
	}
	return o.placement.Place(ctx, record.SpaceID, id, applying.Placement())
}

func (o *moving) begin(
	ctx context.Context,
	record modelrecord.Record,
	move runner.Move,
	note string,
) (
	runner.Move,
	error,
) {
	if move.Phase == runner.MoveApplying {
		return move, nil
	}
	dir, err := o.targetDir(ctx, record, move)
	if err != nil {
		return runner.Move{}, err
	}
	from, err := o.placement.Standing(ctx, domainthread.ID(record.ID))
	if err != nil {
		return runner.Move{}, fmt.Errorf("thread: apply move %s: place it leaves: %w", record.ID, err)
	}
	applying := move.Leaving(from)
	applying.Phase, applying.FromDir, applying.ToDir, applying.Note = runner.MoveApplying, record.Cwd, dir, note
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", applying)
	if err != nil {
		return runner.Move{}, fmt.Errorf("thread: apply move %s: %w", record.ID, err)
	}
	decide := func(
		state modelledger.State,
	) (
		[]modelledger.Row,
		error,
	) {
		if _, quiet := state.MoveReady(); !quiet {
			return nil, fmt.Errorf("thread: apply move %s: %w", record.ID, modelledger.ErrMoveWaits)
		}
		return []modelledger.Row{row}, nil
	}
	if _, _, err = o.ledger.Do(ctx, record.ID, decide); err != nil {
		return runner.Move{}, err
	}
	return applying, nil
}

func (o *moving) targetDir(
	ctx context.Context,
	record modelrecord.Record,
	move runner.Move,
) (
	string,
	error,
) {
	if move.To == "" {
		return o.rootDir(ctx, record)
	}
	target, err := o.placement.State(ctx, move.To)
	if problem.CodeOf(err) == problem.NotFound {
		return "", fmt.Errorf("thread: apply move %s: %w", record.ID, modelrecord.ErrMoveTargetGone)
	}
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: target state: %w", record.ID, err)
	}
	if target.Kind == folder.StateFailed {
		return "", fmt.Errorf("thread: apply move %s: %s: %w", record.ID, target.Reason, modelrecord.ErrMoveTargetFailed)
	}
	if target.Kind == folder.StateBusy && modelrecord.StateOf(record) != modelrecord.StatePending {
		return "", fmt.Errorf("thread: apply move %s: %w", record.ID, modelrecord.ErrMoveTargetBusy)
	}
	dir, err := o.placement.Path(ctx, move.To)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: target path: %w", record.ID, err)
	}
	if dir != "" {
		return dir, nil
	}
	return o.rootDir(ctx, record)
}

func (o *moving) rootDir(
	ctx context.Context,
	record modelrecord.Record,
) (
	string,
	error,
) {
	root, err := o.spaceRoot(ctx, record.SpaceID)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: space root: %w", record.ID, err)
	}
	return root, nil
}

func (o *moving) finish(
	ctx context.Context,
	id string,
	applying runner.Move,
) error {
	done := applying
	done.Phase = ledgermove.Done
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", done)
	if err != nil {
		return fmt.Errorf("thread: apply move %s: %w", id, err)
	}
	if _, _, err := o.ledger.Append(ctx, id, row); err != nil {
		return fmt.Errorf("thread: apply move %s: done: %w", id, err)
	}
	return nil
}
