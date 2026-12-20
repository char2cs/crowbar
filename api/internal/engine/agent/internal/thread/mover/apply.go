package mover

import (
	"context"
	"fmt"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (o *Mover) ApplyMove(
	ctx context.Context,
	id string,
	requestID string,
	note string,
) error {
	record, err := o.deps.Records.Get(ctx, id)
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

func (o *Mover) place(
	ctx context.Context,
	record modelrecord.Record,
	applying runner.Move,
) error {
	placement := folder.Placement{Folder: applying.To}
	if applying.ParentID != applying.To {
		placement.ParentThread = domainthread.ID(applying.ParentID)
	}
	if applying.Order != nil {
		placement.Order = *applying.Order
	}
	if err := o.deps.Placement.Place(ctx, record.SpaceID, domainthread.ID(record.ID), placement); err != nil {
		return fmt.Errorf("thread: apply move %s: place: %w", record.ID, err)
	}
	if record.Cwd == applying.ToDir {
		return nil
	}
	if _, err := o.deps.Records.Apply(ctx, Relocate{ThreadID: record.ID, Cwd: applying.ToDir}); err != nil {
		return fmt.Errorf("thread: apply move %s: cwd: %w", record.ID, err)
	}
	return nil
}

func (o *Mover) begin(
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
	applying := move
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
	if _, _, err = o.deps.Ledger.Do(ctx, record.ID, decide); err != nil {
		return runner.Move{}, err
	}
	return applying, nil
}

func (o *Mover) targetDir(
	ctx context.Context,
	record modelrecord.Record,
	move runner.Move,
) (
	string,
	error,
) {
	target, err := o.deps.Placement.State(ctx, move.To)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: target state: %w", record.ID, err)
	}
	if target.Kind == folder.StateFailed {
		return "", fmt.Errorf("thread: apply move %s: %s: %w", record.ID, target.Reason, modelrecord.ErrMoveTargetFailed)
	}
	if target.Kind == folder.StateBusy && modelrecord.StateOf(record) != modelrecord.StatePending {
		return "", fmt.Errorf("thread: apply move %s: %w", record.ID, modelrecord.ErrMoveTargetBusy)
	}
	dir, err := o.deps.Placement.Path(ctx, move.To)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: target path: %w", record.ID, err)
	}
	if dir != "" {
		return dir, nil
	}
	root, err := o.deps.SpaceRoot(ctx, record.SpaceID)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: space root: %w", record.ID, err)
	}
	return root, nil
}

func (o *Mover) finish(
	ctx context.Context,
	id string,
	applying runner.Move,
) error {
	done := applying
	done.Phase = ledger.MoveDone
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", done)
	if err != nil {
		return fmt.Errorf("thread: apply move %s: %w", id, err)
	}
	if _, _, err := o.deps.Ledger.Append(ctx, id, row); err != nil {
		return fmt.Errorf("thread: apply move %s: done: %w", id, err)
	}
	return nil
}
