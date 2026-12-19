package reconcile

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	member string,
) error {
	if err := r.placement.Drop(ctx, space, thread.ID(member), r.working); err != nil {
		return fmt.Errorf("reconcile: member %s: lift placement row: %w", member, err)
	}
	return nil
}

func (r *Reconcile) cancelOperationsOf(
	ctx context.Context,
	member string,
) error {
	operations, err := r.threadOperations.OpenOfThread(ctx, member)
	if err != nil {
		return fmt.Errorf("reconcile: member %s: list operations: %w", member, err)
	}
	var failures []error
	for _, op := range operations {
		failures = append(failures, r.cancelOperation(ctx, op.ID))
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
