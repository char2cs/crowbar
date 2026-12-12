package structure

import (
	"context"
	"fmt"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (s *Space) Run(
	ctx context.Context,
	task domainfolder.Task,
) error {
	space := task.Operation.Space
	if err := s.removeOwned(ctx, task); err != nil {
		return fmt.Errorf("structure: delete space %s: %w", space, err)
	}
	if err := s.purgeThreads(ctx, space); err != nil {
		return fmt.Errorf("structure: delete space %s: %w", space, err)
	}
	if err := s.folders.Forget(ctx, space); err != nil {
		return fmt.Errorf("structure: delete space %s: folders: %w", space, err)
	}
	err := s.records.Delete(ctx, space)
	if err != nil && problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("structure: delete space %s: record: %w", space, err)
	}
	return nil
}
