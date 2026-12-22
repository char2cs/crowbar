package tracking

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (r *follower) detachWhenGone(
	ctx context.Context,
	fact event.Fact,
) error {
	spaces, err := r.detachment.List(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: path %s: list spaces: %w", fact.Target, err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, r.detachInSpace(ctx, held.ID, fact.Target))
	}
	return errors.Join(failures...)
}

func (r *follower) detachInSpace(
	ctx context.Context,
	spaceID string,
	folderID string,
) error {
	snapshot, err := r.detachment.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("reconcile: path %s: read tree of %s: %w", folderID, spaceID, err)
	}
	held, found := snapshot.Tree.Folder(folderID)
	if !found || !detachable(held) {
		return nil
	}
	present, err := r.detachment.Exists(held.Path)
	if err != nil {
		return fmt.Errorf("reconcile: path %s: stat %s: %w", folderID, held.Path, err)
	}
	if present {
		return nil
	}
	if _, err := r.detachment.Detach(ctx, spaceID, folderID); err != nil {
		return fmt.Errorf("reconcile: path %s: detach: %w", folderID, err)
	}
	return nil
}

func detachable(
	held domainfolder.Folder,
) bool {
	owned := !held.Owner().IsUser()
	ready := held.State.Kind == domainfolder.StateReady
	return owned && ready && !held.Detached && held.Path != ""
}
