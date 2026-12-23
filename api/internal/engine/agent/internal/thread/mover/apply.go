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
)

func (o *moving) ApplyMove(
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
	placement := folder.Placement{Folder: applying.To, Order: folder.NoPosition}
	if applying.ParentID != applying.To {
		placement.ParentThread = domainthread.ID(applying.ParentID)
	}
	if applying.Order != nil {
		placement.Order = *applying.Order
	}
	if err := o.placement.Place(ctx, record.SpaceID, domainthread.ID(record.ID), placement); err != nil {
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
	from, err := o.originDir(ctx, record)
	if err != nil {
		return runner.Move{}, err
	}
	applying := move
	applying.Phase, applying.FromDir, applying.ToDir, applying.Note = runner.MoveApplying, from, dir, note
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
	target, err := o.placement.State(ctx, move.To)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: target state: %w", record.ID, err)
	}
	if target.Kind == folder.StateFailed {
		return "", fmt.Errorf("thread: apply move %s: %s: %w", record.ID, target.Reason, modelrecord.ErrMoveTargetFailed)
	}
	if target.Kind == folder.StateBusy && modelrecord.StateOf(record) != modelrecord.StatePending {
		return "", fmt.Errorf("thread: apply move %s: %w", record.ID, modelrecord.ErrMoveTargetBusy)
	}
	return o.folderDir(ctx, record, move.To)
}

func (o *moving) originDir(
	ctx context.Context,
	record modelrecord.Record,
) (
	string,
	error,
) {
	if record.Cwd != "" {
		return record.Cwd, nil
	}
	held, err := o.folders.FolderOf(ctx, domainthread.ID(record.ID))
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: origin folder: %w", record.ID, err)
	}
	return o.folderDir(ctx, record, held)
}

func (o *moving) folderDir(
	ctx context.Context,
	record modelrecord.Record,
	folderID string,
) (
	string,
	error,
) {
	dir, err := o.pathOf(ctx, record, folderID)
	if err != nil {
		return "", err
	}
	if dir != "" {
		return dir, nil
	}
	root, err := o.spaceRoot(ctx, record.SpaceID)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: space root: %w", record.ID, err)
	}
	return root, nil
}

func (o *moving) pathOf(
	ctx context.Context,
	record modelrecord.Record,
	folderID string,
) (
	string,
	error,
) {
	if folderID == "" {
		return "", nil
	}
	path, err := o.placement.Path(ctx, folderID)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: path of %s: %w", record.ID, folderID, err)
	}
	return path, nil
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
