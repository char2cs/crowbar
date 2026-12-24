package tracking

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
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
		r.retireCreate(ctx, fact.Target),
		r.removeFailedFolders(ctx, fact.Space),
	)
}

func (r *follower) retireCreate(
	ctx context.Context,
	member string,
) error {
	op, err := r.deletion.Get(ctx, member)
	if err != nil {
		return fmt.Errorf("reconcile: member %s: read create: %w", member, err)
	}
	if op == nil || op.Kind != domainoperation.ThreadCreate {
		return nil
	}
	if !op.State.Retryable() {
		return nil
	}
	if _, err := r.deletion.BeginAttempt(ctx, member); err != nil {
		return fmt.Errorf("reconcile: member %s: reopen create: %w", member, err)
	}
	return r.cancelOperation(ctx, member)
}

func (r *follower) removeFailedFolders(
	ctx context.Context,
	spaceID string,
) error {
	snapshot, err := r.deletion.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("reconcile: failed folders of %s: read tree: %w", spaceID, err)
	}
	var failures []error
	for _, held := range snapshot.Tree.Folders() {
		if !leftBehind(snapshot.Tree, held) {
			continue
		}
		failures = append(failures, r.removeEmpty(ctx, held))
	}
	return errors.Join(failures...)
}

func leftBehind(
	layout tree.Tree,
	held domainfolder.Folder,
) bool {
	if held.Owner().IsUser() || held.ForThread() == "" {
		return false
	}
	if _, placed := layout.Placement(held.ForThread()); placed {
		return false
	}
	if held.State.Kind != domainfolder.StateFailed {
		return false
	}
	return !layout.HoldsThreads(held.ID) && len(layout.Children(held.ID)) == 0
}

func (r *follower) removeEmpty(
	ctx context.Context,
	held domainfolder.Folder,
) error {
	if held.Path != "" {
		present, err := r.deletion.Exists(held.Path)
		if err != nil || present {
			return err
		}
	}
	owner := extension.ID(held.Owner().String())
	if err := r.deletion.Remove(ctx, owner, held.Space, domainfolder.Key(held.OwnerKey)); err != nil {
		return fmt.Errorf("reconcile: remove failed folder %s: %w", held.ID, err)
	}
	return nil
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
