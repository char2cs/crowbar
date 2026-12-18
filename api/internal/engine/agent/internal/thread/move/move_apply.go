package move

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	threadstate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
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
	record threadrecord.Record,
	applying ledger.Move,
) error {
	placement := folder.Placement{Folder: applying.To}
	if applying.ParentID != applying.To {
		placement.ParentThread = domain.ThreadID(applying.ParentID)
	}
	if applying.Order != nil {
		placement.Order = *applying.Order
	}
	if err := o.deps.Placement.Place(ctx, record.SpaceID, domain.ThreadID(record.ID), placement); err != nil {
		return fmt.Errorf("thread: apply move %s: place: %w", record.ID, err)
	}
	if record.Cwd == applying.ToDir {
		return nil
	}
	if _, err := o.deps.Records.Apply(ctx, MoveRelocate{ThreadID: record.ID, Cwd: applying.ToDir}); err != nil {
		return fmt.Errorf("thread: apply move %s: cwd: %w", record.ID, err)
	}
	return nil
}

func (o *Mover) begin(
	ctx context.Context,
	record threadrecord.Record,
	move ledger.Move,
	note string,
) (
	ledger.Move,
	error,
) {
	if move.Phase == ledger.MoveApplying {
		return move, nil
	}
	dir, err := o.targetDir(ctx, record, move)
	if err != nil {
		return ledger.Move{}, err
	}
	applying := move
	applying.Phase, applying.FromDir, applying.ToDir, applying.Note = ledger.MoveApplying, record.Cwd, dir, note
	row, err := ledger.NewRow(ledger.KindMove, "", "", applying)
	if err != nil {
		return ledger.Move{}, fmt.Errorf("thread: apply move %s: %w", record.ID, err)
	}
	decide := func(
		state ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if _, quiet := state.MoveReady(); !quiet {
			return nil, fmt.Errorf("thread: apply move %s: %w", record.ID, ledger.ErrMoveWaits)
		}
		return []ledger.Row{row}, nil
	}
	if _, _, err = o.deps.Ledger.Do(ctx, record.ID, decide); err != nil {
		return ledger.Move{}, err
	}
	return applying, nil
}

func (o *Mover) targetDir(
	ctx context.Context,
	record threadrecord.Record,
	move ledger.Move,
) (
	string,
	error,
) {
	target, err := o.deps.Placement.State(ctx, move.To)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: target state: %w", record.ID, err)
	}
	if target.Kind == folder.StateFailed {
		return "", fmt.Errorf("thread: apply move %s: %s: %w", record.ID, target.Reason, fault.ErrMoveTargetFailed)
	}
	if target.Kind == folder.StateBusy && threadstate.Of(record) != threadstate.Pending {
		return "", fmt.Errorf("thread: apply move %s: %w", record.ID, fault.ErrMoveTargetBusy)
	}
	dir, err := o.deps.Placement.Path(ctx, move.To)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: target path: %w", record.ID, err)
	}
	if dir != "" {
		return dir, nil
	}
	root, err := o.deps.Roots.Root(ctx, record.SpaceID)
	if err != nil {
		return "", fmt.Errorf("thread: apply move %s: space root: %w", record.ID, err)
	}
	return root, nil
}

func (o *Mover) finish(
	ctx context.Context,
	id string,
	applying ledger.Move,
) error {
	done := applying
	done.Phase = ledger.MoveDone
	row, err := ledger.NewRow(ledger.KindMove, "", "", done)
	if err != nil {
		return fmt.Errorf("thread: apply move %s: %w", id, err)
	}
	if _, _, err := o.deps.Ledger.Append(ctx, id, row); err != nil {
		return fmt.Errorf("thread: apply move %s: done: %w", id, err)
	}
	return nil
}
