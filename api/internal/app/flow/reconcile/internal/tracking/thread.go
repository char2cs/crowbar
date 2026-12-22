package tracking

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

func (r *follower) settleDeletedThread(
	ctx context.Context,
	fact event.Fact,
) error {
	return errors.Join(
		r.cancelOperationsOf(ctx, fact.Target),
		r.dropDecorations(ctx, fact.Space, threadKind, fact.Target),
		r.liftPlacement(ctx, fact.Space, fact.Target),
	)
}

func (r *follower) liftPlacement(
	ctx context.Context,
	spaceID string,
	member string,
) error {
	if err := r.deletion.Drop(ctx, spaceID, thread.ID(member), r.working); err != nil {
		return fmt.Errorf("reconcile: member %s: lift placement row: %w", member, err)
	}
	return nil
}

func (r *follower) cancelOperationsOf(
	ctx context.Context,
	member string,
) error {
	operations, err := r.deletion.OpenOfThread(ctx, member)
	if err != nil {
		return fmt.Errorf("reconcile: member %s: list operations: %w", member, err)
	}
	var failures []error
	for _, op := range operations {
		failures = append(failures, r.cancelOperation(ctx, op.ID))
	}
	return errors.Join(failures...)
}

func (r *follower) cancelOperation(
	ctx context.Context,
	id string,
) error {
	_, err := r.deletion.Cancel(ctx, id)
	if errors.Is(err, problem.ErrConflict) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reconcile: cancel operation %s: %w", id, err)
	}
	return nil
}

func (r *follower) dropDecorations(
	ctx context.Context,
	spaceID string,
	kind string,
	id string,
) error {
	if err := r.decorations.DeleteTarget(ctx, spaceID, kind, id); err != nil {
		return fmt.Errorf("reconcile: delete decorations of %s %s: %w", kind, id, err)
	}
	return nil
}
