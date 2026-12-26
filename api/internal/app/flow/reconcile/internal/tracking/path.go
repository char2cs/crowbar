package tracking

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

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
	return r.detach(ctx, spaceID, folderID)
}

func (r *follower) detach(
	ctx context.Context,
	spaceID string,
	folderID string,
) error {
	if _, err := r.detachment.Detach(ctx, spaceID, folderID); err != nil {
		return fmt.Errorf("reconcile: path %s: detach: %w", folderID, err)
	}
	return nil
}

func (r *follower) DetachGone(
	ctx context.Context,
) error {
	spaces, err := r.detachment.List(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: paths: list spaces: %w", err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, r.detachGoneInSpace(ctx, held.ID))
	}
	return errors.Join(failures...)
}

func (r *follower) detachGoneInSpace(
	ctx context.Context,
	spaceID string,
) error {
	snapshot, err := r.detachment.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("reconcile: paths: read tree of %s: %w", spaceID, err)
	}
	var failures []error
	for _, held := range snapshot.Tree.Folders() {
		if r.gone(ctx, held) {
			failures = append(failures, r.detach(ctx, spaceID, held.ID))
		}
	}
	return errors.Join(failures...)
}

func (r *follower) gone(
	ctx context.Context,
	held domainfolder.Folder,
) bool {
	if !detachable(held) {
		return false
	}
	present, err := r.detachment.Exists(held.Path)
	if err != nil {
		slog.WarnContext(ctx, "reconcile: paths: stat", "folder", held.ID, "path", held.Path, "err", err)
		return false
	}
	return !present
}

func detachable(
	held domainfolder.Folder,
) bool {
	owned := !held.Owner().IsUser()
	ready := held.State.Kind == domainfolder.StateReady
	return owned && ready && !held.Detached && held.Path != ""
}
