package tracking

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func (r *follower) settleRemovedFolder(
	ctx context.Context,
	fact event.Fact,
) error {
	return errors.Join(
		r.dropDecorations(ctx, fact.Space, folderKind, fact.Target),
		r.reapFolderTerminals(ctx, fact.Target),
	)
}

func (r *follower) settleClosedSpace(
	ctx context.Context,
	fact event.Fact,
) error {
	if err := r.decorations.CloseSpace(ctx, fact.Target); err != nil {
		return fmt.Errorf("reconcile: close space %s: %w", fact.Target, err)
	}
	return nil
}

func (r *follower) reapFolderTerminals(
	ctx context.Context,
	folder string,
) error {
	var failures []error
	for _, held := range r.terminals.SessionsOfFolder(folder) {
		failures = append(failures, r.reapOrphanTerminal(ctx, held))
	}
	return errors.Join(failures...)
}

func (r *follower) threadLives(
	ctx context.Context,
	held domainterminal.FolderSession,
) (
	bool,
	error,
) {
	if held.ThreadID == "" {
		return false, nil
	}
	_, err := r.expiry.Get(ctx, held.ThreadID)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, problem.ErrNotFound) {
		return false, fmt.Errorf("reconcile: terminal %s: look up thread %s: %w", held.ID, held.ThreadID, err)
	}
	return false, nil
}

func (r *follower) reapOrphanTerminal(
	ctx context.Context,
	held domainterminal.FolderSession,
) error {
	kept, err := r.threadLives(ctx, held)
	if err != nil || kept {
		return err
	}
	err = r.terminals.Kill(ctx, held.ID)
	if err != nil && !errors.Is(err, workbench.ErrSessionNotFound) {
		return fmt.Errorf("reconcile: kill terminal %s: %w", held.ID, err)
	}
	return nil
}
