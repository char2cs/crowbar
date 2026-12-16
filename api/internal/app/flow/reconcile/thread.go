package reconcile

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	threadKind = "thread"
	folderKind = "folder"
)

func (r *Reconcile) settleDeletedThread(
	ctx context.Context,
	fact event.Fact,
) error {
	return errors.Join(
		r.cancelOperationsOf(ctx, fact.Target),
		r.dropDecorations(ctx, fact.Space, threadKind, fact.Target),
		r.liftPlacement(ctx, fact.Space, fact.Target),
	)
}

func (r *Reconcile) liftPlacement(
	ctx context.Context,
	space string,
	thread string,
) error {
	if err := r.placement.Drop(ctx, space, domain.ThreadID(thread), r.working); err != nil {
		return fmt.Errorf("reconcile: thread %s: lift placement row: %w", thread, err)
	}
	return nil
}

func (r *Reconcile) cancelOperationsOf(
	ctx context.Context,
	thread string,
) error {
	operations, err := r.threadSnapshots.Snapshot(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: thread %s: list operations: %w", thread, err)
	}
	var failures []error
	for _, op := range operations {
		if op.State.Open() && op.Thread.String() == thread {
			failures = append(failures, r.cancelOperation(ctx, op.ID))
		}
	}
	return errors.Join(failures...)
}

func (r *Reconcile) cancelOperation(
	ctx context.Context,
	id string,
) error {
	_, err := r.threadCancel.Cancel(ctx, id)
	if errors.Is(err, problem.ErrConflict) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reconcile: cancel operation %s: %w", id, err)
	}
	return nil
}

func (r *Reconcile) dropDecorations(
	ctx context.Context,
	space string,
	kind string,
	id string,
) error {
	if err := r.decorations.DeleteTarget(ctx, space, kind, id); err != nil {
		return fmt.Errorf("reconcile: delete decorations of %s %s: %w", kind, id, err)
	}
	return nil
}
