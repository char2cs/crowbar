package reconcile

import (
	"context"
	"errors"
	"fmt"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func (r *Reconcile) reapFolderTerminals(
	ctx context.Context,
	folder string,
) error {
	var failures []error
	for _, held := range r.terminals.SessionsOfFolder(folder) {
		failures = append(failures, r.reapOrphanTerminal(ctx, held))
	}
	return errors.Join(failures...)
}

func (r *Reconcile) reapOrphanTerminal(
	ctx context.Context,
	held domainterminal.FolderSession,
) error {
	if held.ThreadID == "" {
		return nil
	}
	_, err := r.lapseThreads.Get(ctx, held.ThreadID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, problem.ErrNotFound) {
		return fmt.Errorf("reconcile: terminal %s: look up thread %s: %w", held.ID, held.ThreadID, err)
	}
	err = r.terminals.Kill(ctx, held.ID)
	if err != nil && !errors.Is(err, workbench.ErrSessionNotFound) {
		return fmt.Errorf("reconcile: kill terminal %s: %w", held.ID, err)
	}
	return nil
}
