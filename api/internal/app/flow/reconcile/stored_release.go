package reconcile

import (
	"context"
	"errors"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (s *StoredRemovals) release(
	ctx context.Context,
	op domainoperation.Operation,
) (
	blocked bool,
	err error,
) {
	snapshot, err := s.folders.Tree(ctx, op.Space)
	if err != nil {
		return false, fmt.Errorf("reconcile: stored %s: read tree: %w", op.ID, err)
	}
	busy := busyUnderOthers(snapshot.Tree, op)
	var failures []error
	for _, held := range busy {
		failures = append(failures, s.cancelSetup(ctx, held))
	}
	return len(busy) > 0, errors.Join(failures...)
}

func (s *StoredRemovals) cancelSetup(
	ctx context.Context,
	held domainfolder.Folder,
) error {
	id := held.ForThread().String()
	if id == "" {
		return nil
	}
	waiting, err := s.threads.Get(ctx, id)
	if problem.CodeOf(err) == problem.NotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reconcile: stored: read thread %s: %w", id, err)
	}
	if waiting.State != pendingState {
		return nil
	}
	err = s.threads.Delete(ctx, id)
	if err != nil && problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("reconcile: stored: delete pending thread %s: %w", id, err)
	}
	return nil
}
