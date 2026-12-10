package reconcile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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
		r.noteDeletedThread(fact),
	)
}

func (r *Reconcile) cancelOperationsOf(
	ctx context.Context,
	thread string,
) error {
	operations, err := r.threadOps.Snapshot(ctx)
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
	_, err := r.threadOps.Cancel(ctx, id)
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

func (r *Reconcile) noteDeletedThread(
	fact event.Fact,
) error {
	var payload threadPayload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return fmt.Errorf("reconcile: thread %s: payload: %w", fact.Target, err)
	}
	if payload.Folder == "" || len(r.terminals.ListSessionsForThread(fact.Target)) == 0 {
		return nil
	}
	r.deleted.note(payload.Folder, fact.Target)
	return nil
}
